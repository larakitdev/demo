package app_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/larakitdev/demo/app"
	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/laraveltest"
)

// signIn starts the demo and signs in as one of the people of the login page.
func signIn(t *testing.T, email string) *laraveltest.Client {
	t.Helper()
	c := laraveltest.New(t, app.Options(), laraveltest.Env(map[string]string{
		"DATABASE_URL":       "sqlite::memory:",
		"LARAKIT_DEMO_RESET": "0",
	}))
	c.Command("migrate").AssertSuccessful()
	c.WithoutRedirects().PostJSON("/login", map[string]any{"email": email, "password": "password"}).
		AssertStatus(http.StatusFound)
	return c
}

// screens are the screens the visitor finds in the panel.
func screens(c *laraveltest.Client) []string {
	panel := c.GetJSON("/admin/api/panel").AssertOK().JSON[map[string]any]()
	var names []string
	for _, raw := range panel["resources"].([]any) {
		names = append(names, fmt.Sprint(raw.(map[string]any)["name"]))
	}
	return names
}

// save sends a person's roles from the Team's form, with the version the form was opened with.
func save(c *laraveltest.Client, id string, roles []string, status int) {
	opened := c.GetJSON("/admin/api/team/" + id).AssertOK().JSON[map[string]any]()
	c.WithHeader("X-Larakit-Version", fmt.Sprint(opened["version"])).
		PutJSON("/admin/api/team/"+id, map[string]any{"roles": roles}).AssertStatus(status)
}

func TestTheLoginPageOffersTheRoles(t *testing.T) {
	c := laraveltest.New(t, app.Options(), laraveltest.Env(map[string]string{
		"DATABASE_URL": "sqlite::memory:", "LARAKIT_DEMO_RESET": "0",
	}))
	page := c.Get("/login").AssertOK()
	for _, text := range []string{"tom@shop.test", "marta@shop.test", "Editor", "Support"} {
		page.AssertSee(text)
	}
}

func TestAnEditorKeepsTheCatalogue(t *testing.T) {
	c := signIn(t, "tom@shop.test")
	got := screens(c)
	for _, want := range []string{"products", "categories", "brands", "posts", "coupons", "orders", "reviews"} {
		if !slices.Contains(got, want) {
			t.Errorf("an editor should see %s, sees %v", want, got)
		}
	}
	for _, hidden := range []string{"customers", "team", "roles"} {
		if slices.Contains(got, hidden) {
			t.Errorf("an editor should not see %s", hidden)
		}
	}
	c.GetJSON("/admin/api/customers").AssertForbidden()
	c.GetJSON("/admin/api/orders").AssertOK()
	// Orders are only for reading.
	c.PostJSON("/admin/api/orders/1/actions/cancel", map[string]any{}).AssertForbidden()
	c.PatchJSON("/admin/api/products/1/cell", map[string]any{"column": "stock", "value": 12}).AssertOK()
}

func TestSupportAnswersCustomers(t *testing.T) {
	c := signIn(t, "marta@shop.test")
	got := screens(c)
	for _, want := range []string{"orders", "customers", "reviews", "products"} {
		if !slices.Contains(got, want) {
			t.Errorf("support should see %s, sees %v", want, got)
		}
	}
	for _, hidden := range []string{"categories", "brands", "posts", "team", "roles"} {
		if slices.Contains(got, hidden) {
			t.Errorf("support should not see %s", hidden)
		}
	}
	c.GetJSON("/admin/api/customers").AssertOK()
	// Products are only for reading.
	c.PatchJSON("/admin/api/products/1/cell", map[string]any{"column": "stock", "value": 12}).AssertForbidden()
	c.GetJSON("/admin/api/roles").AssertForbidden()
}

func TestTheDemoAccountGivesRolesButNotToItself(t *testing.T) {
	c := signIn(t, "demo@larakit.dev")
	if got := screens(c); !slices.Contains(got, "roles") || !slices.Contains(got, "team") {
		t.Fatalf("the demo account should see the roles and the team, sees %v", got)
	}
	roles := c.GetJSON("/admin/api/roles").AssertOK().JSON[map[string]any]()
	if data, _ := roles["data"].([]any); len(data) != 3 {
		t.Fatalf("want three roles, got %v", roles["data"])
	}

	// Tom (3) becomes support too.
	save(c, "3", []string{"editor", "support"}, http.StatusOK)
	if got, _ := larakit.RolesOf(c.Context(), "3"); !slices.Equal(got, []string{"editor", "support"}) {
		t.Fatalf("Tom's roles = %v", got)
	}
	// Nobody changes their own roles: the demo account (1) keeps admin.
	save(c, "1", []string{}, http.StatusUnprocessableEntity)
	if got, _ := larakit.RolesOf(c.Context(), "1"); !slices.Equal(got, []string{"admin"}) {
		t.Fatalf("the demo account's roles = %v", got)
	}
	// Nobody joins the team here: the team isn't creatable, so there is nothing to post to.
	c.PostJSON("/admin/api/team", map[string]any{"roles": []string{"admin"}}).AssertNotFound()
}
