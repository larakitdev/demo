package admin

import (
	"context"
	"fmt"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
	"github.com/larakitdev/larakit-go/action"
	"go.laravel.com/model"
)

// The steps of a review: a new one waits until someone reads it.
var reviewStatuses = []larakit.Choice{
	{Value: "pending", Label: "Waiting"},
	{Value: "approved", Label: "Approved"},
	{Value: "rejected", Label: "Rejected"},
}

var reviewColors = map[string]string{"pending": "warning", "approved": "success", "rejected": "danger"}

// stars shows a rating of 1 to 5.
var stars = map[string]string{"1": "★☆☆☆☆", "2": "★★☆☆☆", "3": "★★★☆☆", "4": "★★★★☆", "5": "★★★★★"}

func Reviews() *larakit.Resource[models.Review] {
	setStatus := func(status, done string) func(ctx context.Context, v *models.Review) (string, error) {
		return func(ctx context.Context, v *models.Review) (string, error) {
			v.Status = status
			return done, model.Save(ctx, v)
		}
	}
	return larakit.For[models.Review]("reviews", "Reviews").Icon("message").Group("Marketing").
		Columns(
			larakit.Text("title", "Review").Searchable().Description("product.name").Limit(48),
			larakit.Badge("rating", "Rating").Sortable().Labels(stars).
				Colors(map[string]string{"1": "danger", "2": "danger", "3": "warning", "4": "success", "5": "success"}),
			larakit.Text("customer.name", "Customer"),
			larakit.Badge("status", "Status").Sortable().Colors(reviewColors).Labels(choiceLabels(reviewStatuses)),
			larakit.Text("created_at", "Written").Since().Sortable(),
		).
		DefaultSort("-created_at").
		Viewable().
		// Reviews come from customers: the team reads, approves and fixes them, but writes none.
		AllowCreate(func(context.Context) bool { return false }).
		Form(func(in models.ReviewInput, v *models.Review) {
			v.Status, v.Title, v.Body = in.Status, in.Title, in.Body
		},
			larakit.ToggleButtons("status", "Status").Choices(reviewStatuses...).
				Colors(map[string]string{"pending": "warning", "approved": "success", "rejected": "danger"}),
			larakit.TextInput("title", "Title").Required(),
			larakit.Textarea("body", "Review").Rows(5),
		).
		Filters(
			larakit.SelectFilter[models.Review]("status", "Status", reviewStatuses...),
			larakit.SelectFilter[models.Review]("rating", "Rating",
				larakit.Choice{Value: 5, Label: "5 stars"}, larakit.Choice{Value: 4, Label: "4 stars"},
				larakit.Choice{Value: 3, Label: "3 stars"}, larakit.Choice{Value: 2, Label: "2 stars"}, larakit.Choice{Value: 1, Label: "1 star"}),
			larakit.SelectFilterFrom[models.Review, models.Product]("product", "Product", "name", nil).Column("product_id"),
		).
		Actions(
			action.New("approve", "Approve", setStatus("approved", "The review is on the shop.")).Icon("check").Color("success").
				Authorize(func(_ context.Context, v *models.Review) bool { return v.Status != "approved" }),
			action.New("reject", "Reject", setStatus("rejected", "The review is hidden.")).Icon("x").Danger().
				Authorize(func(_ context.Context, v *models.Review) bool { return v.Status != "rejected" }),
		).
		BulkActions(action.NewBulk("approve", "Approve", func(ctx context.Context, reviews []*models.Review) (string, error) {
			for _, v := range reviews {
				v.Status = "approved"
				if err := model.Save(ctx, v); err != nil {
					return "", err
				}
			}
			return fmt.Sprintf("%d approved.", len(reviews)), nil
		}).Icon("check")).
		Deletable()
}
