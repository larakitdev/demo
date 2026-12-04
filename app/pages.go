package app

import (
	"context"
	"sync"

	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// StoreSettings is what the Settings page keeps.
type StoreSettings struct {
	Name         string  `json:"name"`
	Email        string  `json:"email"`
	Open         bool    `json:"open"`
	FreeShipping float64 `json:"free_shipping"`
}

func (s *StoreSettings) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.Name, rule.Required, rule.Max(50)),
		rule.Field(&s.Email, rule.Required, rule.Email, rule.Max(150)),
		rule.Field(&s.FreeShipping, rule.Min(0.0), rule.Max(1000.0)),
	)
}

// The demo keeps its settings in memory; a real shop keeps them in a table. They start over with the demo.
var (
	settingsMu    sync.Mutex
	firstSettings = StoreSettings{Name: "Bean There", Email: "hello@beanthere.shop", Open: true, FreeShipping: 40}
	settings      = firstSettings
)

// Settings is a page of the panel with a form and a Save button.
func Settings() *larakit.Page {
	return larakit.NewPage("settings", "Settings").Icon("gear").Group("Shop").
		Description("How the shop greets its customers.").
		Form(larakit.NewPageForm(loadSettings, saveSettings,
			larakit.TextInput("name", "Shop name").Required(),
			larakit.TextInput("email", "Contact email").Email().Required(),
			larakit.Toggle("open", "Open for orders").OnColor("success").Helper("When off, the store takes no new orders."),
			larakit.TextInput("free_shipping", "Free shipping over").Numeric().Min(0).Step(0.01).Prefix("$"),
		))
}

func loadSettings(context.Context) (StoreSettings, error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	return settings, nil
}

func saveSettings(_ context.Context, in StoreSettings) (string, error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	settings = in
	return "Settings saved.", nil
}

func resetSettings() {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	settings = firstSettings
}

// customerOrders is a page of each customer, in the ⋮ menu of the row: what they bought.
func customerOrders() *larakit.Page {
	mine := func(ctx context.Context, q *model.Builder[Order]) *model.Builder[Order] {
		c := larakit.Record[Customer](ctx)
		return q.WhereEq("customer_id", c.ID)
	}
	return larakit.NewPage("orders", "Order history").Icon("cart").
		Description("What this customer has bought.").
		Widgets(
			larakit.Stats("totals", "Totals", func(ctx context.Context) ([]larakit.Stat, error) {
				c := larakit.Record[Customer](ctx)
				q := func() *model.Builder[Order] { return mine(ctx, model.Query[Order]()) }
				orders, err := q().Count(ctx)
				if err != nil {
					return nil, err
				}
				spent, err := q().WhereIn("status", earning).Sum[float64](ctx, "total")
				if err != nil {
					return nil, err
				}
				open, err := q().WhereIn("status", []any{"pending", "paid"}).Count(ctx)
				return []larakit.Stat{
					{Label: "Orders", Value: orders, Icon: "cart"},
					{Label: "Spent", Value: dollars(spent), Icon: "credit-card"},
					{Label: "Not shipped yet", Value: open, Icon: "truck", Note: "Pending or paid"},
					{Label: "Customer since", Value: c.CreatedAt.Format("2 Jan 2006"), Icon: "calendar"},
				}, err
			}).Wide(),
			larakit.List("latest", "Latest orders", 10, func(ctx context.Context, q *model.Builder[Order]) *model.Builder[Order] {
				return mine(ctx, q).OrderByDesc("placed_at")
			},
				larakit.Text("number", "Order"),
				larakit.Text("placed_at", "Placed").DateTime(),
				larakit.Badge("status", "Status").Colors(statusColors).Labels(statusLabels()),
				larakit.Text("total", "Total").Money("USD").End(),
			).Screen("orders").Wide(),
		)
}

// pendingOrders is the number next to Orders in the menu.
func pendingOrders(ctx context.Context) (int, error) {
	return model.Query[Order]().WhereEq("status", "pending").Count(ctx)
}
