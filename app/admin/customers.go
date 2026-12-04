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
				larakit.Select("country", "Country", models.Countries...).Searchable().Clearable(),
			).Columns(2),
		).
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
