package admin

import (
	"context"
	"fmt"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
	"github.com/larakitdev/larakit-go/action"
	"go.laravel.com/model"
)

func Products() *larakit.Resource[models.Product] {
	return larakit.For[models.Product]("products", "Products").Icon("package").Group("Shop").GloballySearchable().
		Columns(
			larakit.Image("image", "").Size(36),
			larakit.Text("name", "Name").Sortable().Searchable().Description("sku"),
			larakit.Text("category.name", "Category"),
			larakit.Text("brand.name", "Brand").Toggleable(),
			larakit.Text("price", "Price").Money("USD").Sortable().End(),
			larakit.Text("stock", "Stock").Number(0).Sortable().End(),
			larakit.Bool("active", "Active").Center(),
			larakit.Text("sku", "SKU").Searchable().Copyable().Hidden(),
			larakit.Text("updated_at", "Updated").Since().Sortable().Hidden(),
		).
		DefaultSort("name").
		AllowCreate(room[models.Product]).
		Form(func(in models.ProductInput, p *models.Product) {
			p.Name, p.SKU, p.CategoryID, p.BrandID, p.Description = in.Name, in.SKU, in.CategoryID, in.BrandID, in.Description
			p.Price, p.Stock, p.Active, p.Image = in.Price, in.Stock, in.Active, in.Image
		},
			larakit.Section("Product",
				larakit.TextInput("name", "Name").Required().Autofocus(),
				larakit.TextInput("sku", "SKU").Required().Helper("The code on the shelf and the label."),
				larakit.SelectFrom[models.Category]("category_id", "Category", "name", nil).Required().
					Creating(addCategory, larakit.TextInput("name", "Name").Required()),
				larakit.SelectFrom[models.Brand]("brand_id", "Brand", "name", nil).Required().
					Creating(addBrand, larakit.TextInput("name", "Name").Required(), larakit.TextInput("country", "Country")),
				larakit.Textarea("description", "Description").Rows(4).SpanFull(),
			).Columns(2),
			larakit.Section("Price and stock",
				larakit.TextInput("price", "Price").Numeric().Min(0).Step(0.01).Prefix("$").Required(),
				larakit.TextInput("stock", "In stock").Integer().Min(0).Suffix("pcs").Default(0),
				larakit.Toggle("active", "For sale").OnColor("success").Default(true).Helper("Hidden from the store when off."),
			).Columns(3),
			larakit.Section("Image",
				larakit.FileUpload("image", "Photo").Image().MaxSize(1024).Directory("products"),
			),
		).
		Filters(
			larakit.SelectFilterFrom[models.Product, models.Category]("category", "Category", "name", nil).Column("category_id"),
			larakit.SelectFilterFrom[models.Product, models.Brand]("brand", "Brand", "name", nil).Column("brand_id"),
			larakit.YesNoFilter[models.Product]("active", "For sale"),
			larakit.ToggleFilter[models.Product]("low", "Running low", func(_ context.Context, q *model.Builder[models.Product]) *model.Builder[models.Product] {
				return q.Where("stock", "<", 10)
			}),
		).
		Deletable().
		HeaderActions(
			larakit.HeaderAction("restock", "Restock low items", func(ctx context.Context) (string, error) {
				low, err := model.Query[models.Product]().WhereEq("active", true).Where("stock", "<", 10).Get(ctx)
				if err != nil {
					return "", err
				}
				for i := range low {
					low[i].Stock += 25
					if err := model.Save(ctx, &low[i]); err != nil {
						return "", err
					}
				}
				if len(low) == 0 {
					return "All active products are well stocked.", nil
				}
				return fmt.Sprintf("Restocked %d products (+25 pcs each).", len(low)), nil
			}).Icon("refresh").Confirm("Add 25 pcs to every active product with fewer than 10 in stock?"),
		).
		BulkActions(action.NewBulk("hide", "Take off sale", func(ctx context.Context, products []*models.Product) (string, error) {
			for _, p := range products {
				p.Active = false
				if err := model.Save(ctx, p); err != nil {
					return "", err
				}
			}
			return fmt.Sprintf("%d taken off sale.", len(products)), nil
		}).Icon("archive"))
}
