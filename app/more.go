package app

import (
	"context"
	"fmt"
	"time"

	larakit "github.com/larakitdev/larakit/go"
	"github.com/larakitdev/larakit/go/action"
	"go.laravel.com/model"
)

func Brands() *larakit.Resource[Brand] {
	return larakit.For[Brand]("brands", "Brands").Icon("briefcase").Group("Shop").
		Columns(
			larakit.Text("name", "Name").Sortable().Searchable(),
			larakit.Text("country", "Country").Sortable().Placeholder("—"),
			larakit.Text("website", "Website").Copyable().Placeholder("—"),
		).
		DefaultSort("name").
		AllowCreate(room[Brand]).
		Form(func(in BrandInput, b *Brand) { b.Name, b.Country, b.Website = in.Name, in.Country, in.Website },
			larakit.TextInput("name", "Name").Required().Autofocus(),
			larakit.TextInput("country", "Country"),
			larakit.TextInput("website", "Website").URL().Prefix("https://"),
		).
		Deletable().
		// A brand that still has products stays.
		AllowDelete(func(ctx context.Context, b *Brand) bool {
			n, err := model.Query[Product]().WhereEq("brand_id", b.ID).Count(ctx)
			return err == nil && n == 0
		})
}

func Reviews() *larakit.Resource[Review] {
	setStatus := func(status, done string) func(ctx context.Context, v *Review) (string, error) {
		return func(ctx context.Context, v *Review) (string, error) {
			v.Status = status
			return done, model.Save(ctx, v)
		}
	}
	return larakit.For[Review]("reviews", "Reviews").Icon("message").Group("Marketing").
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
		Form(func(in ReviewInput, v *Review) { v.Status, v.Title, v.Body = in.Status, in.Title, in.Body },
			larakit.ToggleButtons("status", "Status").Choices(reviewStatuses...).
				Colors(map[string]string{"pending": "warning", "approved": "success", "rejected": "danger"}),
			larakit.TextInput("title", "Title").Required(),
			larakit.Textarea("body", "Review").Rows(5),
		).
		Filters(
			larakit.SelectFilter[Review]("status", "Status", reviewStatuses...),
			larakit.SelectFilter[Review]("rating", "Rating",
				larakit.Choice{Value: 5, Label: "5 stars"}, larakit.Choice{Value: 4, Label: "4 stars"},
				larakit.Choice{Value: 3, Label: "3 stars"}, larakit.Choice{Value: 2, Label: "2 stars"}, larakit.Choice{Value: 1, Label: "1 star"}),
			larakit.SelectFilterFrom[Review, Product]("product", "Product", "name", nil).Column("product_id"),
		).
		Actions(
			action.New("approve", "Approve", setStatus("approved", "The review is on the shop.")).Icon("check").Color("success").
				Authorize(func(_ context.Context, v *Review) bool { return v.Status != "approved" }),
			action.New("reject", "Reject", setStatus("rejected", "The review is hidden.")).Icon("x").Danger().
				Authorize(func(_ context.Context, v *Review) bool { return v.Status != "rejected" }),
		).
		BulkActions(action.NewBulk("approve", "Approve", func(ctx context.Context, reviews []*Review) (string, error) {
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

func Coupons() *larakit.Resource[Coupon] {
	return larakit.For[Coupon]("coupons", "Coupons").Icon("tag").Group("Marketing").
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
		AllowCreate(room[Coupon]).
		Form(func(in CouponInput, c *Coupon) {
			c.Code, c.Kind, c.Amount, c.MaxUses, c.Active, c.ExpiresAt = in.Code, in.Kind, in.Amount, in.MaxUses, in.Active, in.ExpiresAt
		},
			larakit.Section("Coupon",
				larakit.TextInput("code", "Code").Required().Helper("Customers type this at checkout.").Autocapitalize("characters"),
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
			larakit.YesNoFilter[Coupon]("active", "Active"),
			larakit.ToggleFilter[Coupon]("expired", "Expired", func(_ context.Context, q *model.Builder[Coupon]) *model.Builder[Coupon] {
				return q.Where("expires_at", "<", time.Now().UTC())
			}),
		).
		Deletable()
}

func Posts() *larakit.Resource[Post] {
	return larakit.For[Post]("posts", "Blog posts").Icon("file").Group("Content").GloballySearchable().
		Columns(
			larakit.Text("title", "Title").Sortable().Searchable(),
			larakit.Text("user.name", "Author"),
			larakit.Badge("status", "Status").Sortable().Colors(postColors).Labels(choiceLabels(postStatuses)),
			larakit.Bool("featured", "Featured").Center().Toggleable(),
			larakit.Text("published_at", "Published").Date().Sortable().Placeholder("—"),
		).
		DefaultSort("-published_at").
		Viewable().
		AllowCreate(room[Post]).
		Form(func(in PostInput, p *Post) {
			p.Title, p.UserID, p.Excerpt, p.Body, p.Status, p.Featured, p.PublishedAt =
				in.Title, in.UserID, in.Excerpt, in.Body, in.Status, in.Featured, in.PublishedAt
		},
			larakit.Tabs(
				larakit.Tab("Content",
					larakit.TextInput("title", "Title").Required().Autofocus(),
					larakit.Textarea("excerpt", "Excerpt").Rows(2).Helper("Shown in the list of posts."),
					larakit.Textarea("body", "Body").Rows(12).Autosize(),
				),
				larakit.Tab("Publishing",
					larakit.SelectFrom[User]("user_id", "Author", "name", nil).Required(),
					larakit.ToggleButtons("status", "Status").Choices(postStatuses...).Default("draft"),
					larakit.DateTimePicker("published_at", "Publish at").VisibleWhen("status", "scheduled", "published").
						RequiredWhen("status", "scheduled"),
					larakit.Toggle("featured", "Featured on the home page"),
				),
			),
		).
		Filters(
			larakit.SelectFilter[Post]("status", "Status", postStatuses...),
			larakit.SelectFilterFrom[Post, User]("author", "Author", "name", nil).Column("user_id"),
			larakit.YesNoFilter[Post]("featured", "Featured"),
		).
		Actions(
			action.New("publish", "Publish now", func(ctx context.Context, p *Post) (string, error) {
				now := time.Now().UTC()
				p.Status, p.PublishedAt = "published", &now
				return "“" + p.Title + "” is live.", model.Save(ctx, p)
			}).Icon("send").Authorize(func(_ context.Context, p *Post) bool { return p.Status != "published" }),
		).
		Deletable()
}

// Team lists who works in the panel. It only shows them: the demo can't add people or change passwords.
func Team() *larakit.Resource[User] {
	return larakit.For[User]("team", "Team").Icon("shield").Group("People").
		Columns(
			larakit.Text("name", "Name").Sortable().Searchable().Description("email"),
			larakit.Badge("role", "Role").Labels(map[string]string{"admin": "Admin", "editor": "Editor", "support": "Support"}).
				Colors(map[string]string{"admin": "primary", "editor": "info", "support": "gray"}),
			larakit.Text("created_at", "Joined").Date().Sortable(),
		).
		DefaultSort("name")
}

func choiceLabels(list []larakit.Choice) map[string]string {
	labels := map[string]string{}
	for _, c := range list {
		labels[fmt.Sprint(c.Value)] = c.Label
	}
	return labels
}
