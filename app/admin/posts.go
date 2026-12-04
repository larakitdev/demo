package admin

import (
	"context"
	"time"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
	"github.com/larakitdev/larakit-go/action"
	"go.laravel.com/model"
)

var postStatuses = []larakit.Choice{
	{Value: "draft", Label: "Draft"},
	{Value: "scheduled", Label: "Scheduled"},
	{Value: "published", Label: "Published"},
}

var postColors = map[string]string{"draft": "gray", "scheduled": "info", "published": "success"}

func Posts() *larakit.Resource[models.Post] {
	return larakit.For[models.Post]("posts", "Blog posts").Icon("file").Group("Content").GloballySearchable().
		Columns(
			larakit.Text("title", "Title").Sortable().Searchable(),
			larakit.Text("user.name", "Author"),
			larakit.Badge("status", "Status").Sortable().Colors(postColors).Labels(choiceLabels(postStatuses)),
			larakit.Bool("featured", "Featured").Center().Toggleable(),
			larakit.Text("published_at", "Published").Date().Sortable().Placeholder("—"),
		).
		DefaultSort("-published_at").
		Viewable().
		AllowCreate(room[models.Post]).
		Form(func(in models.PostInput, p *models.Post) {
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
					larakit.SelectFrom[models.User]("user_id", "Author", "name", nil).Required(),
					larakit.ToggleButtons("status", "Status").Choices(postStatuses...).Default("draft"),
					larakit.DateTimePicker("published_at", "Publish at").VisibleWhen("status", "scheduled", "published").
						RequiredWhen("status", "scheduled"),
					larakit.Toggle("featured", "Featured on the home page"),
				),
			),
		).
		Filters(
			larakit.SelectFilter[models.Post]("status", "Status", postStatuses...),
			larakit.SelectFilterFrom[models.Post, models.User]("author", "Author", "name", nil).Column("user_id"),
			larakit.YesNoFilter[models.Post]("featured", "Featured"),
		).
		Actions(
			action.New("publish", "Publish now", func(ctx context.Context, p *models.Post) (string, error) {
				now := time.Now().UTC()
				p.Status, p.PublishedAt = "published", &now
				return "“" + p.Title + "” is live.", model.Save(ctx, p)
			}).Icon("send").Authorize(func(_ context.Context, p *models.Post) bool { return p.Status != "published" }),
		).
		Deletable()
}
