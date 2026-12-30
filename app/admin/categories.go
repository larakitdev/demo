package admin

import (
	"context"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

func Categories() *larakit.Resource[models.Category] {
	return larakit.For[models.Category]("categories", "Categories").Icon("folder").Group("Shop").
		Columns(
			larakit.TextColumn("position").Label("Order").Number(0).Sortable().End(),
			larakit.TextColumn("name").Sortable().Searchable(),
		).
		DefaultSort("position").
		Reorderable("position").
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
	n, err := model.Query[models.Category]().Count(ctx)
	if err != nil {
		return larakit.Choice{}, err
	}
	c := models.Category{Name: in.Name, Position: int64(n + 1)}
	err = model.Create(ctx, &c)
	return larakit.Choice{Value: c.ID, Label: c.Name}, nameTaken(err)
}

// nameTaken puts the error of a name that is in use under the name, in the form of a new option. The panel does this
// itself in the forms of records.
func nameTaken(err error) error {
	if !db.IsUniqueViolation(err) {
		return err
	}
	return &web.InputError{Fields: validation.Errors{{Field: "name", Messages: []string{"This value is already in use."}}}}
}
