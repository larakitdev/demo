package admin

import (
	"context"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/model"
)

func Categories() *larakit.Resource[models.Category] {
	return larakit.For[models.Category]("categories", "Categories").Icon("folder").Group("Shop").
		Columns(larakit.Text("name", "Name").Sortable().Searchable()).
		DefaultSort("name").
		AllowCreate(room[models.Category]).
		Form(func(in models.CategoryInput, c *models.Category) { c.Name = in.Name }, larakit.TextInput("name", "Name").Required()).
		Deletable().
		// A category that still has products stays.
		AllowDelete(func(ctx context.Context, c *models.Category) bool {
			n, err := model.Query[models.Product]().WhereEq("category_id", c.ID).Count(ctx)
			return err == nil && n == 0
		})
}

func addCategory(ctx context.Context, in models.CategoryInput) (larakit.Choice, error) {
	if !room[models.Category](ctx) {
		return larakit.Choice{}, errFull
	}
	c := models.Category{Name: in.Name}
	err := model.Create(ctx, &c)
	return larakit.Choice{Value: c.ID, Label: c.Name}, err
}
