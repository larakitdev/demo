package admin

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/larakitdev/demo/app/models"
	"github.com/larakitdev/demo/app/themes"
	larakit "github.com/larakitdev/larakit-go"
	stars "github.com/larakitdev/larakit/plugins/stars"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

func Panel() *larakit.Panel {
	type quickNoteIn struct {
		Subject string `json:"subject"`
		Message string `json:"message"`
	}
	p := &larakit.Panel{
		Name: "Larakit", Path: "/admin",
		Access: func(r *web.Request) bool { return auth.Check(r) },
		// What each person may do comes from their roles, which the Roles screen changes. The demo account
		// may do everything.
		Roles: &larakit.Roles{User: auth.ID, Super: demoAccount},
		// The demo signs people in on its own page, which fills in the demo account. "Log out" posts to its /logout.
		Auth: larakit.AppAuth("/login").Logout("/logout"),
		// The icon in the browser's tab is in app/views/app.html, and app/brand/panel.css, which hides the topbar's
		// extras when the window is narrow, is imported in resources/css/app.css.
		Logo: "/brand/logo.svg", LogoDark: "/brand/logo-dark.svg",
		// resources/js/larakit/components/PanelBrand.tsx draws the logo at the top of the menu, and the files in
		// parts/ draw the other parts the demo changes.
		Parts: map[string]string{
			"brand": "PanelBrand", "nav": "parts/Nav", "topbar": "parts/Topbar", "header": "parts/Header",
			"table": "parts/Table", "cell": "parts/Cell", "filters": "parts/Filters", "pagination": "parts/Pagination",
			"form": "parts/Form", "section": "parts/Section", "button": "parts/Button", "empty": "parts/Empty",
		},
		Screens: []larakit.Screen{
			Orders(), Products(), Categories(), Brands(),
			Reviews(), Coupons(),
			Posts(),
			Customers(), Team(),
		},
		Dashboard:     dashboard(),
		Pages:         []*larakit.Page{Settings(), UIKit()},
		Dates:         30,
		Locale:        os.Getenv("LARAKIT_LOCALE"),
		Notifications: notifications(),
		User: func(r *web.Request) *larakit.Visitor {
			if u := auth.User[models.User](r); u != nil {
				return &larakit.Visitor{Name: u.Name, Detail: u.Email}
			}
			return nil
		},
		UserMenu: []larakit.Link{{Label: "Documentation", Href: "https://larakit.com/docs", Icon: "book"}},
		Links: []larakit.Link{
			{Label: "UI Kit", Href: "#/ui-kit", Icon: "star", Color: "primary", Variant: "soft", Size: "sm", Badge: "Kit"},
			{Label: "Larakit on GitHub", Href: "https://github.com/larakitdev/larakit", Icon: "code"},
		},
		Layout: larakit.Layout{Form: cmp.Or(os.Getenv("LARAKIT_FORM"), "page"), Groups: "collapsible"},
		// A button in the topbar to try the eight theme presets, and Larakit's example plugin: the reviews' ratings
		// as stars, their average on the dashboard and on a page of its own. Their browser parts are their ui folders,
		// copied to resources/js/larakit/plugins, which resources/js/app.tsx passes to larakit({ plugins }).
		Plugins: []*larakit.Plugin{themes.Plugin(), stars.Plugin(averageRating)},
	}
	p.TopbarAction(
		larakit.HeaderAsk("quick-note", "Dispatch Notice", func(_ context.Context, in quickNoteIn) (string, error) {
			return "Notice dispatched: " + in.Subject, nil
		},
			larakit.TextInput("subject", "Subject").Required().Placeholder("Roast batch #42 ready"),
			larakit.Textarea("message", "Message").Rows(3).Placeholder("Optional note for the team..."),
		).Icon("send").Color("indigo").Soft().Size("sm").
			SlideOver().
			ModalEyebrow("TOPBAR ACTION").
			ModalDescription("Send a quick notice right from the panel topbar without overriding any component.").
			ModalSubmitLabel("Send Notice"),
	)
	p.RolesScreen(larakit.RolesScreenGroup("People"))
	p.RenderHook("topbar.start", larakit.HookBadge(liveDemo()).Icon("star").Color("teal"))
	return p
}

// liveDemo is the badge in the topbar, with the version of Larakit the demo is built with.
func liveDemo() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == "github.com/larakitdev/larakit-go" {
				return "Live Demo · " + dep.Version
			}
		}
	}
	return "Live Demo"
}

// demoAccount says whether the visitor signed in with the demo account, who may do everything.
func demoAccount(ctx context.Context) bool {
	u := auth.User[models.User](ctx)
	return u != nil && u.Email == models.DemoEmail
}

// Most rows a table may have: what the demo starts with, and a little room to try things.
var most = map[string]int{
	"customers": 300, "categories": 30, "brands": 30, "products": 100, "orders": 1700,
	"order_items": 5000, "reviews": 400, "coupons": 60, "posts": 60,
}

// room says whether a table may have one more row.
func room[T any](ctx context.Context) bool {
	var zero T
	limit, ok := most[tableOf(zero)]
	if !ok {
		return true
	}
	n, err := model.Query[T]().Count(ctx)
	return err == nil && n < limit
}

func tableOf(m any) string {
	switch m.(type) {
	case models.Customer:
		return "customers"
	case models.Category:
		return "categories"
	case models.Brand:
		return "brands"
	case models.Product:
		return "products"
	case models.Order:
		return "orders"
	case models.OrderItem:
		return "order_items"
	case models.Review:
		return "reviews"
	case models.Coupon:
		return "coupons"
	case models.Post:
		return "posts"
	}
	return ""
}

// errFull answers a form that adds to a full table.
var errFull = &web.InputError{Fields: validation.Errors{{Field: "name", Messages: []string{"The demo is full. It starts over at the next reset."}}}}

func choices(values []string) []larakit.Choice {
	list := make([]larakit.Choice, len(values))
	for i, v := range values {
		list[i] = larakit.Choice{Value: v, Label: v}
	}
	return list
}

func choiceLabels(list []larakit.Choice) map[string]string {
	labels := map[string]string{}
	for _, c := range list {
		labels[fmt.Sprint(c.Value)] = c.Label
	}
	return labels
}
