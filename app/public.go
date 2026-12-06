package app

import (
	"context"
	"embed"
	"errors"
	"os"
	"strings"

	"github.com/larakitdev/demo/app/admin"
	"github.com/larakitdev/demo/app/models"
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
	demoEmail    = models.DemoEmail
	demoPassword = "password"
)

// others are the people the login page also signs in as, to see the panel with fewer permissions. They have
// the demo account's password.
var others = []loginAs{
	{Name: "Tom Becker", Role: "Editor", Email: "tom@shop.test", About: "Products, categories, brands, coupons and the blog"},
	{Name: "Marta Ruiz", Role: "Support", Email: "marta@shop.test", About: "Orders, customers and reviews"},
}

// loginAs is a person the login page offers.
type loginAs struct {
	Name, Role, Email, About string
}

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
	route.Post("/logout", logout)
	for _, name := range []string{"logo.svg", "logo-dark.svg", "icon.svg"} {
		route.Get("/brand/"+name, func(*web.Request) *web.Response {
			svg, _ := brand.ReadFile("brand/" + name)
			return web.Text(string(svg)).WithHeader("Content-Type", "image/svg+xml").
				WithHeader("Cache-Control", "public, max-age=86400")
		})
	}
	route.Get("/brand/panel.css", func(*web.Request) *web.Response {
		css, _ := brand.ReadFile("brand/panel.css")
		return web.Text(string(css)).WithHeader("Content-Type", "text/css; charset=utf-8").
			WithHeader("Cache-Control", "public, max-age=3600")
	})
}

// loginPage is what the login page shows.
type loginPage struct {
	Email, Password string
	Others          []loginAs
}

func showLogin(*web.Request) *web.Response {
	return web.View("login", loginPage{Email: demoEmail, Password: demoPassword, Others: others})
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

// logout signs out and goes back to the login page.
func logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/login")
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

// resetEvery is how often the demo starts over: LARAKIT_DEMO_RESET, such as "30m". The default is an
// hour, and "0" never resets.
func resetEvery() string {
	every := os.Getenv("LARAKIT_DEMO_RESET")
	if every == "" {
		return "1h"
	}
	return every
}

// reset empties the tables and the uploaded photos, and fills the tables again. The roles start over too.
// The team stays, so people stay signed in.
func reset(ctx context.Context) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		for _, empty := range []func(ctx context.Context) (int64, error){
			model.Query[models.OrderItem]().Delete, model.Query[models.Review]().Delete, model.Query[models.Order]().Delete,
			model.Query[models.Post]().Delete, model.Query[models.Product]().Delete, model.Query[models.Coupon]().Delete,
			model.Query[models.Customer]().Delete, model.Query[models.Category]().Delete, model.Query[models.Brand]().Delete,
		} {
			if _, err := empty(ctx); err != nil {
				return err
			}
		}
		if err := fill(ctx); err != nil {
			return err
		}
		return admin.StartRoles(ctx)
	})
	if err != nil {
		return err
	}
	admin.ResetSettings()
	admin.ResetUIKit()
	return storage.From(ctx).DeleteDirectory(ctx, "products")
}
