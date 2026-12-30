package admin

import (
	"context"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/model"
)

func Brands() *larakit.Resource[models.Brand] {
	return larakit.For[models.Brand]("brands", "Brands").Icon("briefcase").Group("Shop").
		Columns(
			larakit.Text("name", "Name").Sortable().Searchable(),
			larakit.Text("country", "Country").Sortable().Placeholder("—"),
			larakit.Text("website", "Website").Copyable().Placeholder("—"),
		).
		DefaultSort("name").
		AllowCreate(room[models.Brand]).
		Form(func(in models.BrandInput, b *models.Brand) {
			b.Name, b.Country, b.Website = in.Name, in.Country, in.Website
		},
			larakit.TextInput("name", "Name").Required().Autofocus(),
			larakit.TextInput("country", "Country"),
			larakit.TextInput("website", "Website").URL().Prefix("https://"),
		).
		Deletable().
		// A brand that still has products stays.
		AllowDelete(func(ctx context.Context, b *models.Brand) bool {
			n, err := model.Query[models.Product]().WhereEq("brand_id", b.ID).Count(ctx)
			return err == nil && n == 0
		})
}

func addBrand(ctx context.Context, in models.BrandInput) (larakit.Choice, error) {
	if !room[models.Brand](ctx) {
		return larakit.Choice{}, errFull
	}
	b := models.Brand{Name: in.Name, Country: in.Country, Website: in.Website}
	err := model.Create(ctx, &b)
	return larakit.Choice{Value: b.ID, Label: b.Name}, nameTaken(err)
}
