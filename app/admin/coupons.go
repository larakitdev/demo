package admin

import (
	"context"
	"time"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/model"
)

func Coupons() *larakit.Resource[models.Coupon] {
	return larakit.For[models.Coupon]("coupons", "Coupons").Icon("tag").Group("Marketing").
		Columns(
			larakit.Text("code", "Code").Sortable().Searchable().Copyable(),
			larakit.Badge("kind", "Discount").Labels(map[string]string{"percent": "Percent", "fixed": "Fixed amount"}).
				Colors(map[string]string{"percent": "info", "fixed": "primary"}),
			larakit.Text("amount", "Amount").Number(0).End(),
			larakit.Text("uses", "Used").Number(0).Sortable().End(),
			larakit.Text("max_uses", "Limit").Number(0).Placeholder("—").End().Toggleable(),
			larakit.Bool("active", "Active").Center(),
			larakit.Text("expires_at", "Expires").Date().Sortable().Placeholder("Never"),
		).
		DefaultSort("code").
		AllowCreate(room[models.Coupon]).
		Form(func(in models.CouponInput, c *models.Coupon) {
			c.Code, c.Kind, c.Amount, c.MaxUses, c.Active, c.ExpiresAt = in.Code, in.Kind, in.Amount, in.MaxUses, in.Active, in.ExpiresAt
		},
			larakit.Section("Coupon",
				larakit.TextInput("code", "Code").Required().Copyable().Helper("Customers type this at checkout.").Autocapitalize("characters"),
				larakit.Radio("kind", "Discount").Choices(
					larakit.Choice{Value: "percent", Label: "Percent", Description: "Off the whole order"},
					larakit.Choice{Value: "fixed", Label: "Fixed amount", Description: "Dollars off the order"},
				).Default("percent").Required(),
				larakit.TextInput("amount", "Amount").Numeric().Min(0).Step(1).Default(10),
			).Columns(2),
			larakit.Section("Limits",
				larakit.TextInput("max_uses", "Times it can be used").Integer().Min(0).Default(0).Helper("0 is no limit."),
				larakit.DateTimePicker("expires_at", "Expires"),
				larakit.Toggle("active", "Active").OnColor("success").Default(true),
			).Columns(3),
		).
		Filters(
			larakit.YesNoFilter[models.Coupon]("active", "Active"),
			larakit.ToggleFilter[models.Coupon]("expired", "Expired", func(_ context.Context, q *model.Builder[models.Coupon]) *model.Builder[models.Coupon] {
				return q.Where("expires_at", "<", time.Now().UTC())
			}),
		).
		Deletable()
}
