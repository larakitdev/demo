package admin

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// startingRoles are the roles the demo starts with. Each says, by its permission names, what it may do.
var startingRoles = []struct {
	name, label string
	may         func(permission string) bool
}{
	{"admin", "Admin", func(string) bool { return true }},
	// Editors keep the catalogue and the blog. They see the orders and reviews, but can't change them, and
	// not the revenue or where customers live.
	{"editor", "Editor", func(p string) bool {
		return on(p, "products", "categories", "brands", "posts", "coupons", "page.ui-kit") ||
			slices.Contains([]string{"orders.view", "reviews.view", "notifications"}, p) ||
			(strings.HasPrefix(p, "widget.") && p != "widget.revenue" && p != "widget.by-region")
	}},
	// Support answers customers: orders, customers and reviews. They see the products, but can't change them.
	{"support", "Support", func(p string) bool {
		return on(p, "orders", "order-items", "customers", "reviews", "widget", "page.ui-kit") ||
			slices.Contains([]string{"products.view", "coupons.view", "notifications", "topbar.action.quick-note"}, p)
	}},
}

// on says whether a permission belongs to one of these screens, pages or groups.
func on(permission string, prefixes ...string) bool {
	for _, prefix := range prefixes {
		if permission == prefix || strings.HasPrefix(permission, prefix+".") {
			return true
		}
	}
	return false
}

// StartRoles puts the roles back as the demo starts: the three roles, each person with the one their row
// names. Whatever visitors changed on the Roles screen or in the Team's forms is gone.
func StartRoles(ctx context.Context) error {
	panel := Panel()
	if err := panel.Check(); err != nil {
		return err
	}
	for _, table := range []string{"larakit_role_users", "larakit_role_permissions", "larakit_roles"} {
		if _, err := db.Table(table).Delete(ctx); err != nil {
			return err
		}
	}
	for _, role := range startingRoles {
		var permissions []string
		for _, p := range panel.Permissions() {
			if role.may(p.Name) {
				permissions = append(permissions, p.Name)
			}
		}
		if err := larakit.SaveRole(ctx, larakit.Role{Name: role.name, Label: role.label, Permissions: permissions}); err != nil {
			return err
		}
	}
	team, err := model.Query[models.User]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	for _, u := range team {
		if u.Role == "" {
			continue
		}
		if err := larakit.GiveRole(ctx, fmt.Sprint(u.ID), u.Role); err != nil {
			return err
		}
	}
	return nil
}
