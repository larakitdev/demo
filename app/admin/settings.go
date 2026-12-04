package admin

import (
	"context"
	"sync"

	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// StoreSettings holds the shop configuration shown on the Settings page.
type StoreSettings struct {
	Name         string  `json:"name"`
	Email        string  `json:"email"`
	Open         bool    `json:"open"`
	FreeShipping float64 `json:"free_shipping"`
}

func (s *StoreSettings) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.Name, rule.Required, rule.Max(50)),
		rule.Field(&s.Email, rule.Required, rule.Email, rule.Max(150)),
		rule.Field(&s.FreeShipping, rule.Min(0.0), rule.Max(1000.0)),
	)
}

var (
	settingsMu    sync.Mutex
	firstSettings = StoreSettings{Name: "Bean There", Email: "hello@beanthere.shop", Open: true, FreeShipping: 40}
	settings      = firstSettings
)

// Settings is a page of the panel with a form and a Save button.
func Settings() *larakit.Page {
	return larakit.NewPage("settings", "Settings").Icon("gear").Group("Shop").
		Description("How the shop greets its customers.").
		Form(larakit.NewPageForm(loadSettings, saveSettings,
			larakit.TextInput("name", "Shop name").Required(),
			larakit.TextInput("email", "Contact email").Email().Required(),
			larakit.Toggle("open", "Open for orders").OnColor("success").Helper("When off, the store takes no new orders."),
			larakit.TextInput("free_shipping", "Free shipping over").Numeric().Min(0).Step(0.01).Prefix("$"),
		))
}

func loadSettings(context.Context) (StoreSettings, error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	return settings, nil
}

func saveSettings(_ context.Context, in StoreSettings) (string, error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	settings = in
	return "Settings saved.", nil
}

// ResetSettings restores settings when the demo resets.
func ResetSettings() {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	settings = firstSettings
}
