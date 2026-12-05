package admin

import (
	"cmp"
	"context"
	"fmt"
	"os"

	"github.com/larakitdev/demo/app/models"
	"github.com/larakitdev/demo/app/themes"
	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

func Panel() *larakit.Panel {
	return &larakit.Panel{
		Name: "Larakit", Path: "/admin",
		Access: func(r *web.Request) bool { return auth.Check(r) },
		Login:  "/login",
		Logout: auth.Logout,
		Logo:   "/brand/logo.svg", LogoDark: "/brand/logo-dark.svg", Favicon: "/brand/icon.svg",
		Screens: []larakit.Screen{
			Orders(), Products(), Categories(), Brands(),
			Reviews(), Coupons(),
			Posts(),
			Customers(), Team(),
		},
		Dashboard:     dashboard(),
		Pages:         []*larakit.Page{Settings(), UIKit()},
		Dates:         30,
		Locale:        os.Getenv("LARAKIT_LOCALE"),
		Notifications: notifications(),
		User: func(r *web.Request) *larakit.Visitor {
			if u := auth.User[models.User](r); u != nil {
				return &larakit.Visitor{Name: u.Name, Detail: u.Email}
			}
			return nil
		},
		UserMenu: []larakit.Link{{Label: "Documentation", Href: "https://github.com/larakitdev/larakit/tree/main/docs", Icon: "book"}},
		Links:    []larakit.Link{{Label: "Larakit on GitHub", Href: "https://github.com/larakitdev/larakit", Icon: "code"}},
		Layout:   larakit.Layout{Form: cmp.Or(os.Getenv("LARAKIT_FORM"), "page"), Groups: "collapsible"},
		// A button in the topbar to try the eight theme presets.
		Plugins: []*larakit.Plugin{themes.Plugin()},
	}
}

// Most rows a table may have: what the demo starts with, and a little room to try things.
var most = map[string]int{
	"customers": 300, "categories": 30, "brands": 30, "products": 100, "orders": 1700,
	"reviews": 400, "coupons": 60, "posts": 60,
}

// room says whether a table may have one more row.
func room[T any](ctx context.Context) bool {
	var zero T
	limit, ok := most[tableOf(zero)]
	if !ok {
		return true
	}
	n, err := model.Query[T]().Count(ctx)
	return err == nil && n < limit
}

func tableOf(m any) string {
	switch m.(type) {
	case models.Customer:
		return "customers"
	case models.Category:
		return "categories"
	case models.Brand:
		return "brands"
	case models.Product:
		return "products"
	case models.Order:
		return "orders"
	case models.Review:
		return "reviews"
	case models.Coupon:
		return "coupons"
	case models.Post:
		return "posts"
	}
	return ""
}

// errFull answers a form that adds to a full table.
var errFull = &web.InputError{Fields: validation.Errors{{Field: "name", Messages: []string{"The demo is full. It starts over at the next reset."}}}}

func choices(values []string) []larakit.Choice {
	list := make([]larakit.Choice, len(values))
	for i, v := range values {
		list[i] = larakit.Choice{Value: v, Label: v}
	}
	return list
}

func choiceLabels(list []larakit.Choice) map[string]string {
	labels := map[string]string{}
	for _, c := range list {
		labels[fmt.Sprint(c.Value)] = c.Label
	}
	return labels
}
