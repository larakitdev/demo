package admin

import (
	"context"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/model"
)

func Customers() *larakit.Resource[models.Customer] {
	return larakit.For[models.Customer]("customers", "Customers").Icon("users").Group("People").GloballySearchable().
		Columns(
			larakit.Text("name", "Name").Sortable().Searchable().Description("email"),
			larakit.Text("email", "Email").Searchable().Copyable().Hidden(),
			larakit.Text("phone", "Phone").Placeholder("—").Toggleable(),
			larakit.Text("city", "City").Sortable(),
			larakit.Text("country", "Country").Sortable(),
			larakit.Text("created_at", "Customer since").Date().Sortable().Toggleable(),
		).
		DefaultSort("name").
		PerPage(10, 25, 50).DefaultPerPage(10).
		Viewable().
		AllowCreate(room[models.Customer]).
		Form(func(in models.CustomerInput, c *models.Customer) { in.Fill(c) },
			larakit.Section("Contact",
				larakit.TextInput("name", "Name").Required().Autocomplete("off"),
				larakit.TextInput("email", "Email").Email().Required(),
				larakit.TextInput("phone", "Phone").Tel(),
			).Columns(2),
			larakit.Section("Address",
				larakit.TextInput("city", "City"),
				larakit.Select("country").Label("Country").Choices(choices(models.Countries)...).Searchable().Clearable(),
			).Columns(2),
		).
		RecordPages(customerOrders()).
		Filters(larakit.SelectFilter[models.Customer]("country", "Country", choices(models.Countries)...).Multiple()).
		Deletable().
		// A customer with orders stays, so the orders keep their customer.
		AllowDelete(func(ctx context.Context, c *models.Customer) bool {
			n, err := model.Query[models.Order]().WhereEq("customer_id", c.ID).Count(ctx)
			return err == nil && n == 0
		})
}

func addCustomer(ctx context.Context, in models.CustomerInput) (larakit.Choice, error) {
	if !room[models.Customer](ctx) {
		return larakit.Choice{}, errFull
	}
	var c models.Customer
	in.Fill(&c)
	err := model.Create(ctx, &c)
	return larakit.Choice{Value: c.ID, Label: c.Name}, err
}

func customerOrders() *larakit.Page {
	mine := func(ctx context.Context, q *model.Builder[models.Order]) *model.Builder[models.Order] {
		c := larakit.Record[models.Customer](ctx)
		return q.WhereEq("customer_id", c.ID)
	}
	return larakit.NewPage("orders", "Order history").Icon("cart").
		Description("What this customer has bought.").
		Widgets(
			larakit.Stats("totals", "Totals", func(ctx context.Context) ([]larakit.Stat, error) {
				c := larakit.Record[models.Customer](ctx)
				q := func() *model.Builder[models.Order] { return mine(ctx, model.Query[models.Order]()) }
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
			larakit.List("latest", "Latest orders", 10, func(ctx context.Context, q *model.Builder[models.Order]) *model.Builder[models.Order] {
				return mine(ctx, q).OrderByDesc("placed_at")
			},
				larakit.Text("number", "Order"),
				larakit.Text("placed_at", "Placed").DateTime(),
				larakit.Badge("status", "Status").Colors(statusColors).Labels(statusLabels()),
				larakit.Text("total", "Total").Money("USD").End(),
			).Screen("orders").Wide(),
		)
}
