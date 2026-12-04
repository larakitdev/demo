package app

import (
	"context"
	"embed"
	"errors"
	"os"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// The demo account, which the login page fills in.
const (
	demoEmail    = "demo@larakit.dev"
	demoPassword = "password"
)

var (
	//go:embed views
	views embed.FS
	//go:embed brand
	brand embed.FS
)

// routes are the login page, the logos and a way to the panel.
func routes(route *routing.Router, _ *config.Config) {
	route.Redirect("/", "/admin")
	route.Redirect("/favicon.ico", "/brand/icon.svg")
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", showLogin).Name("login")
		route.Post("/login", login)
	})
	for _, name := range []string{"logo.svg", "logo-dark.svg", "icon.svg"} {
		route.Get("/brand/"+name, func(*web.Request) *web.Response {
			svg, _ := brand.ReadFile("brand/" + name)
			return web.Text(string(svg)).WithHeader("Content-Type", "image/svg+xml").
				WithHeader("Cache-Control", "public, max-age=86400")
		})
	}
}

// loginPage is what the login page shows.
type loginPage struct {
	Email, Password string
}

func showLogin(*web.Request) *web.Response {
	return web.View("login", loginPage{Email: demoEmail, Password: demoPassword})
}

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// login signs in. Five wrong tries in a minute wait for the next minute.
func login(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many tries. Please wait a minute."))
		}
		return web.Fail(err)
	}
	// Everyone shares the demo account, so nobody is remembered: signing out signs out only this browser.
	if err := auth.Attempt(r, form.Email, form.Password, false); err != nil {
		_ = rate.Hit(r, key, limit)
		return web.Fail(err)
	}
	_ = rate.Clear(r, key)
	return auth.RedirectIntended("/admin")
}

// limitWrites lets each visitor change at most 30 things a minute and 300 a day, counted by
// address: everyone signs in with the same account. Reading is never limited.
func limitWrites(r *web.Request, next web.Next) *web.Response {
	switch r.Method {
	case "GET", "HEAD", "OPTIONS":
		return next(r)
	}
	return middleware.Throttle{
		Limit: rate.PerMinute(30), And: []rate.Limit{rate.PerDay(300)},
		Bucket: "demo-writes", By: "ip:" + r.IP(),
	}.Handle(r, next)
}

// Most rows a table may have: what the demo starts with, and a little room to try things.
var most = map[string]int{
	"customers": 300, "categories": 30, "brands": 30, "products": 100, "orders": 1700,
	"reviews": 400, "coupons": 60, "posts": 60,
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
	case Customer:
		return "customers"
	case Category:
		return "categories"
	case Brand:
		return "brands"
	case Product:
		return "products"
	case Order:
		return "orders"
	case Review:
		return "reviews"
	case Coupon:
		return "coupons"
	case Post:
		return "posts"
	}
	return ""
}

// errFull answers a form that adds to a full table.
var errFull = &web.InputError{Fields: validation.Errors{{Field: "name", Messages: []string{"The demo is full. It starts over at the next reset."}}}}

// resetEvery is how often the demo starts over: LARAKIT_DEMO_RESET, such as "30m". The default is an
// hour, and "0" never resets.
func resetEvery() string {
	every := os.Getenv("LARAKIT_DEMO_RESET")
	if every == "" {
		return "1h"
	}
	return every
}

// reset empties the tables and the uploaded photos, and fills the tables again. The team stays, so
// people stay signed in.
func reset(ctx context.Context) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		for _, empty := range []func(ctx context.Context) (int64, error){
			model.Query[Review]().Delete, model.Query[Order]().Delete, model.Query[Post]().Delete,
			model.Query[Product]().Delete, model.Query[Coupon]().Delete, model.Query[Customer]().Delete,
			model.Query[Category]().Delete, model.Query[Brand]().Delete,
		} {
			if _, err := empty(ctx); err != nil {
				return err
			}
		}
		return fill(ctx)
	})
	if err != nil {
		return err
	}
	resetSettings()
	return storage.From(ctx).DeleteDirectory(ctx, "products")
}
