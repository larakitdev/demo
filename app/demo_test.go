package app_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/larakitdev/demo/app"
	"github.com/larakitdev/demo/app/admin"
	"go.laravel.com/laraveltest"
)

func TestDemoPanelAndPhase5Showcase(t *testing.T) {
	if err := admin.Panel().Check(); err != nil {
		t.Fatalf("Panel.Check() failed: %v", err)
	}

	c := laraveltest.New(
		t,
		app.Options(),
		laraveltest.Env(map[string]string{
			"DATABASE_URL":       "sqlite::memory:",
			"LARAKIT_DEMO_RESET": "0",
		}),
	)
	c.Command("migrate").AssertSuccessful()

	// Unauthenticated API access is blocked, and demo login works cleanly.
	c.GetJSON("/admin/api/panel").AssertStatus(http.StatusUnauthorized)
	c.WithoutRedirects().PostJSON("/login", map[string]any{
		"email":    "demo@larakit.dev",
		"password": "password",
	}).AssertStatus(http.StatusFound)

	// Verify /admin/api/panel metadata exposes Phase 1-4 features.
	panel := c.GetJSON("/admin/api/panel").AssertOK().JSON[map[string]any]()
	resources, _ := panel["resources"].([]any)
	byName := map[string]map[string]any{}
	for _, raw := range resources {
		if m, ok := raw.(map[string]any); ok {
			byName[fmt.Sprint(m["name"])] = m
		}
	}

	// The larger tables have pages of 10 and let the visitor choose more.
	for _, name := range []string{"orders", "products", "customers"} {
		list := c.GetJSON("/admin/api/" + name).AssertOK().JSON[map[string]any]()
		if rows, _ := list["data"].([]any); len(rows) != 10 || list["lastPage"].(float64) < 2 {
			t.Fatalf("%s: %d rows of %v on the first of %v pages, want 10 and more pages", name, len(rows), list["total"], list["lastPage"])
		}
		more := c.GetJSON("/admin/api/" + name + "?perPage=25").AssertOK().JSON[map[string]any]()
		if rows, _ := more["data"].([]any); len(rows) != 25 {
			t.Fatalf("%s: %d rows with perPage=25", name, len(rows))
		}
		t.Logf("%s: %v records", name, list["total"])
	}

	// 1. Orders: tabs, summaries, groups, exportable, infolist, relations.
	ordersRes := byName["orders"]
	if ordersRes == nil {
		t.Fatal("missing orders resource")
	}
	if tabs, _ := ordersRes["tabs"].([]any); len(tabs) != 6 {
		t.Fatalf("orders tabs len = %d, want 6", len(tabs))
	}
	if groups, _ := ordersRes["groups"].([]any); len(groups) != 2 {
		t.Fatalf("orders groups len = %d, want 2", len(groups))
	}
	if ordersRes["defaultGroup"] != "status" {
		t.Fatalf("orders defaultGroup = %v, want status", ordersRes["defaultGroup"])
	}
	if ordersRes["infolist"] == nil {
		t.Fatal("orders infolist missing")
	}
	if rels, _ := ordersRes["relations"].([]any); len(rels) != 1 {
		t.Fatalf("orders relations len = %d, want 1", len(rels))
	}

	ordersList := c.GetJSON("/admin/api/orders").AssertOK().JSON[map[string]any]()
	if ordersList["tabCounts"] == nil || ordersList["summaries"] == nil {
		t.Fatalf("expected tabCounts and summaries in orders list: %v", ordersList)
	}
	orderShow := c.GetJSON("/admin/api/orders/1").AssertOK().JSON[map[string]any]()
	infolist, _ := orderShow["infolist"].(map[string]any)
	if infolist == nil || infolist["items"] == nil {
		t.Fatalf("expected order 1 infolist with items, got %v", orderShow["infolist"])
	}
	orderItems := c.GetJSON("/admin/api/orders/1/relations/items").AssertOK().JSON[map[string]any]()
	if total, _ := orderItems["total"].(float64); total < 1 {
		t.Fatalf("expected seeded order items for order 1, got total=%v", orderItems["total"])
	}
	expOrders := c.Get("/admin/api/orders/export").AssertOK()
	if !strings.Contains(expOrders.Body, "Order #") {
		t.Fatalf("unexpected orders export CSV header: %q", expOrders.Body[:min(80, len(expOrders.Body))])
	}

	// 2. Products: inline edits, icon/iconColors, deferFilters, filtersLayout, exportable, importable.
	c.PatchJSON("/admin/api/products/1/cell", map[string]any{"column": "active", "value": false}).AssertOK()
	c.PatchJSON("/admin/api/products/1/cell", map[string]any{"column": "stock", "value": 42}).AssertOK()
	c.PatchJSON("/admin/api/products/1/cell", map[string]any{"column": "stock", "value": -5}).AssertUnprocessable()

	// 3. Categories: reorderable.
	c.PostJSON("/admin/api/categories/reorder", map[string]any{"ids": []string{"2", "1", "3"}}).AssertOK()

	// 4. Dashboard: AreaSeries, PieChart, AreaChart, widget Filters.
	c.GetJSON("/admin/api/dashboard/revenue?filter_status=delivered").AssertOK()
	c.GetJSON("/admin/api/dashboard/by-category?filter_metric=stock").AssertOK()
	c.GetJSON("/admin/api/dashboard/daily-orders").AssertOK()

	// 5. UI Kit page loads, saves, and runs SlideOver action cleanly (including Phase 1-3 fields).
	uiKit := c.GetJSON("/admin/api/ui-kit/form").AssertOK().JSON[map[string]any]()
	values, _ := uiKit["values"].(map[string]any)
	if values == nil {
		t.Fatal("expected ui-kit values")
	}
	c.PostJSON("/admin/api/ui-kit/form", values).AssertOK()
	c.PostJSON("/admin/api/ui-kit/actions/slide-over-demo", map[string]any{
		"subject": "Batch #42",
		"message": "Ready for dispatch",
	}).AssertOK()

	// 6. Orders tabs & relation item creation work cleanly.
	pendingOrders := c.GetJSON("/admin/api/orders?tab=pending").AssertOK().JSON[map[string]any]()
	if pendingOrders["data"] == nil {
		t.Fatal("expected orders pending tab response")
	}

	// 7. Native styled topbar link, TopbarActions, and RenderHooks are exposed and executable.
	links, _ := panel["links"].([]any)
	var uiKitLink map[string]any
	for _, raw := range links {
		if m, ok := raw.(map[string]any); ok && m["label"] == "UI Kit" {
			uiKitLink = m
			break
		}
	}
	if uiKitLink == nil || uiKitLink["href"] != "/admin/ui-kit" || uiKitLink["color"] != "primary" || uiKitLink["variant"] != "soft" || uiKitLink["size"] != "sm" || uiKitLink["badge"] != "Kit" {
		t.Fatalf("unexpected styled UI Kit topbar link: %v", uiKitLink)
	}

	topbarActions, _ := panel["topbarActions"].([]any)
	if len(topbarActions) != 1 {
		t.Fatalf("topbarActions len = %d, want 1", len(topbarActions))
	}
	quickNote, _ := topbarActions[0].(map[string]any)
	if quickNote["name"] != "quick-note" || quickNote["slideOver"] != true || quickNote["color"] != "indigo" || quickNote["variant"] != "soft" || quickNote["size"] != "sm" {
		t.Fatalf("unexpected quick-note topbar action: %v", quickNote)
	}

	hooks, _ := panel["hooks"].(map[string]any)
	topbarStart, _ := hooks["topbar.start"].([]any)
	if len(topbarStart) != 1 {
		t.Fatalf("hooks[topbar.start] len = %d, want 1", len(topbarStart))
	}
	badgeHook, _ := topbarStart[0].(map[string]any)
	if badgeHook["type"] != "badge" || !strings.HasPrefix(fmt.Sprint(badgeHook["label"]), "Live Demo") || badgeHook["icon"] != "star" || badgeHook["color"] != "teal" {
		t.Fatalf("unexpected topbar.start hook item: %v", badgeHook)
	}

	actResp := c.PostJSON("/admin/api/topbar/actions/quick-note", map[string]any{
		"subject": "Roast batch #42",
		"message": "Ready for fulfillment",
	}).AssertOK().JSON[map[string]any]()
	if actResp["message"] != "Notice dispatched: Roast batch #42" {
		t.Fatalf("unexpected topbar action response: %v", actResp)
	}
}
