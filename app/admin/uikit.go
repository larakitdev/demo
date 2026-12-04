package admin

import (
	"context"
	"sync"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// UIKitState holds live interactive values for the UI Kit showcase page.
type UIKitState struct {
	FullName      string   `json:"full_name"`
	Email         string   `json:"email"`
	Website       string   `json:"website"`
	Phone         string   `json:"phone"`
	SecretKey     string   `json:"secret_key"`
	DiscountCode  string   `json:"discount_code"`
	Price         float64  `json:"price"`
	Quantity      int      `json:"quantity"`
	RegionTag     string   `json:"region_tag"`
	BrandColor    string   `json:"brand_color"`
	RichContent   string   `json:"rich_content"`
	PlainNotes    string   `json:"plain_notes"`
	Category      string   `json:"category"`
	Tags          []string `json:"tags"`
	Plan          string   `json:"plan"`
	Priority      string   `json:"priority"`
	Channels      []string `json:"channels"`
	LaunchDate    string   `json:"launch_date"`
	WindowAt      string   `json:"window_at"`
	DailyDigestAt string   `json:"daily_digest_at"`
	PublicVisible bool     `json:"public_visible"`
	AcceptedTerms bool     `json:"accepted_terms"`
	EnableWebhook bool     `json:"enable_webhook"`
	WebhookURL    string   `json:"webhook_url"`
	WebhookSecret string   `json:"webhook_secret"`
	InternalMemo  string   `json:"internal_memo"`
	CustomLabel   string   `json:"custom_label"`
	CompactNote   string   `json:"compact_note"`
}

func (u *UIKitState) Rules() validation.Rules {
	return validation.For(u,
		rule.Field(&u.FullName, rule.Required, rule.Max(80)),
		rule.Field(&u.Email, rule.Required, rule.Email, rule.Max(120)),
		rule.Field(&u.Quantity, rule.Min(1), rule.Max(1000)),
	)
}

var (
	uiKitMu    sync.Mutex
	firstUIKit = UIKitState{
		FullName:      "Bean There Roastery",
		Email:         "design@beanthere.shop",
		Website:       "https://larakit.com",
		Phone:         "(555) 234-8910",
		DiscountCode:  "ROAST-2026",
		Price:         24.50,
		Quantity:      12,
		RegionTag:     "Istanbul",
		BrandColor:    "#0e7a4d",
		RichContent:   "<h2>Single-Origin Notes</h2><p>Smooth <strong>dark chocolate</strong> and <em>toasted hazelnut</em> finish with bright citrus acidity.</p><ul><li>Harvested at 1,850m elevation</li><li>Washed &amp; sun-dried process</li></ul><blockquote>Crafted for everyday espresso and pour-over bars.</blockquote>",
		PlainNotes:    "Auto-growing textarea for warehouse packing slips and custom kitchen notes.",
		Category:      "espresso",
		Tags:          []string{"single-origin", "organic"},
		Plan:          "pro",
		Priority:      "high",
		Channels:      []string{"web", "email"},
		LaunchDate:    "2026-12-10",
		WindowAt:      "2026-12-10T09:30:00Z",
		DailyDigestAt: "09:00:00",
		PublicVisible: true,
		AcceptedTerms: true,
		EnableWebhook: true,
		WebhookURL:    "https://hooks.example.com/orders",
		WebhookSecret: "whsec_demo_94f2a8c1",
		InternalMemo:  "Collapsible sections keep secondary settings tidy until needed.",
		CustomLabel:   "Aside headers align neatly next to their form card.",
		CompactNote:   "Compact padding reduces vertical height on dense forms.",
	}
	uiKitState = firstUIKit
)

// UIKit showcases every field type, layout container, widget, badge, and action built into Larakit.
func UIKit() *larakit.Page {
	type announceIn struct {
		Title string `json:"title"`
		Tone  string `json:"tone"`
	}
	return larakit.NewPage("ui-kit", "UI Kit").Icon("star").Group("Showcase").
		Description("Every built-in field, layout container, badge tone, widget, and action in one live sandbox.").
		Actions(
			larakit.HeaderAsk("preview-toast", "Test Modal Form", func(_ context.Context, in announceIn) (string, error) {
				return "Modal submitted: " + in.Title + " (" + in.Tone + ").", nil
			},
				larakit.TextInput("title", "Headline").Required().Placeholder("Summer roast launch"),
				larakit.ToggleButtons("tone", "Tone").Choices(
					larakit.Choice{Value: "primary", Label: "Primary"},
					larakit.Choice{Value: "success", Label: "Success"},
					larakit.Choice{Value: "warning", Label: "Warning"},
				).Colors(map[string]string{"primary": "primary", "success": "success", "warning": "warning"}).Default("primary").Required(),
			).Icon("send").Color("primary"),
			larakit.HeaderAction("reset-kit", "Reset Showcase", func(context.Context) (string, error) {
				ResetUIKit()
				return "UI Kit values restored.", nil
			}).Icon("refresh").Confirm("Restore all UI Kit fields to their starting values?"),
		).
		Widgets(
			larakit.Stats("kit-overview", "Component Inventory", func(context.Context) ([]larakit.Stat, error) {
				return []larakit.Stat{
					{Label: "Field Types", Value: 14, Note: "Text, Rich, Color, Dates, Select, Toggles", Icon: "edit", Color: "primary"},
					{Label: "Layout Containers", Value: 5, Note: "Section, Fieldset, Tabs, Grid, Aside", Icon: "folder", Color: "info"},
					{Label: "Built-in Locales", Value: len(larakit.Locales), Note: "Including 5 RTL languages + vendor overrides", Icon: "globe", Color: "success"},
				}, nil
			}).Wide(),
			larakit.List("kit-orders", "Semantic Status Badges & Formatted Columns", 5, func(_ context.Context, q *model.Builder[models.Order]) *model.Builder[models.Order] {
				return q.OrderByDesc("placed_at")
			},
				larakit.Text("number", "Order").Copyable(),
				larakit.Badge("status", "Status Tone").Colors(statusColors).Labels(statusLabels()),
				larakit.Text("total", "Money").Money("USD").End(),
				larakit.Text("placed_at", "Relative Time").Since(),
			).Screen("orders"),
			larakit.List("kit-products", "Boolean, Rating & Price Columns", 5, func(_ context.Context, q *model.Builder[models.Product]) *model.Builder[models.Product] {
				return q.OrderBy("id")
			},
				larakit.Text("name", "Product"),
				larakit.Bool("active", "Active"),
				larakit.Text("stock", "Stock").Number(0).End(),
				larakit.Text("price", "Price").Money("USD").End(),
			).Screen("products"),
		).
		Form(larakit.NewPageForm(loadUIKit, saveUIKit,
			larakit.Section("Text Inputs & Masks",
				larakit.TextInput("full_name", "Text Input").Required().Placeholder("Company or store name").Helper("Supports placeholder, helper, hint, prefix, suffix & copy."),
				larakit.TextInput("email", "Email Input").Email().Required().Hint("Validated"),
				larakit.TextInput("website", "URL Input").URL().Copyable(),
				larakit.TextInput("phone", "Masked Phone").Tel().Mask("(999) 999-9999").Placeholder("(555) 000-0000"),
				larakit.TextInput("secret_key", "Revealable Password").Password().Revealable().Placeholder("Enter API secret"),
				larakit.TextInput("discount_code", "Copyable Prefix/Suffix").Prefix("CODE-").Suffix("· LIVE").Copyable(),
				larakit.TextInput("price", "Numeric Input").Numeric().Min(0).Step(0.01).Prefix("$"),
				larakit.TextInput("quantity", "Integer Input").Integer().Min(1).Max(1000).Suffix("pcs"),
				larakit.TextInput("region_tag", "Datalist Input").Datalist("Istanbul", "London", "Berlin", "Tokyo", "New York"),
				larakit.TextInput("brand_color", "Color Picker").Color().Helper("Synchronizes native color swatch and hex string."),
			).Description("All single-line input variants arranged in a 2-column grid.").Columns(2),

			larakit.Section("Rich Editor & Textarea",
				larakit.RichEditor("rich_content", "Rich Text Editor").
					Placeholder("Write formatted prose with headings, lists, links, quotes, or code...").
					Helper("Sanitizes pasted HTML and exports clean semantic markup."),
				larakit.Textarea("plain_notes", "Textarea (Autosize)").Rows(3).Autosize(),
			).Description("Multi-line content editing controls."),

			larakit.Tabs(
				larakit.Tab("Selects & Choices",
					larakit.Select("category", "Grouped Searchable Select").Searchable().Clearable().Choices(
						larakit.Choice{Value: "espresso", Label: "Espresso Roast", Group: "Coffee", Description: "Rich body and cocoa finish"},
						larakit.Choice{Value: "filter", Label: "Filter Roast", Group: "Coffee", Description: "Clean floral and fruit clarity"},
						larakit.Choice{Value: "decaf", Label: "Swiss Water Decaf", Group: "Coffee", Description: "Caffeine-free chocolate sweetness"},
						larakit.Choice{Value: "grinder", Label: "Burr Grinders", Group: "Gear", Description: "Precision flat & conical burrs"},
					),
					larakit.Select("tags", "Multi-Select Chips").Multiple().Searchable().MaxItems(3).Choices(
						larakit.Choice{Value: "single-origin", Label: "Single Origin"},
						larakit.Choice{Value: "organic", Label: "Organic"},
						larakit.Choice{Value: "fair-trade", Label: "Fair Trade"},
						larakit.Choice{Value: "micro-lot", Label: "Micro-lot"},
					),
					larakit.Radio("plan", "Radio Cards").Inline().Choices(
						larakit.Choice{Value: "starter", Label: "Starter", Description: "Up to 3 team members"},
						larakit.Choice{Value: "pro", Label: "Pro", Description: "Unlimited resources"},
						larakit.Choice{Value: "enterprise", Label: "Enterprise", Description: "Custom SLA & SSO"},
					),
					larakit.ToggleButtons("priority", "Colored Toggle Buttons").Grouped().Choices(
						larakit.Choice{Value: "low", Label: "Low"},
						larakit.Choice{Value: "medium", Label: "Medium"},
						larakit.Choice{Value: "high", Label: "High"},
					).Colors(map[string]string{"low": "gray", "medium": "info", "high": "warning"}),
					larakit.CheckboxList("channels", "Checkbox List (Select All)").SelectAll().Columns(2).Choices(
						larakit.Choice{Value: "web", Label: "Storefront Web"},
						larakit.Choice{Value: "email", Label: "Email Digest"},
						larakit.Choice{Value: "sms", Label: "SMS Alerts"},
						larakit.Choice{Value: "push", Label: "Push Notifications"},
					),
				).Columns(2),
				larakit.Tab("Dates & Switches",
					larakit.DatePicker("launch_date", "Date Picker"),
					larakit.DateTimePicker("window_at", "DateTime Picker"),
					larakit.TimePicker("daily_digest_at", "Time Picker (Seconds)").Seconds(),
					larakit.Grid(2,
						larakit.Toggle("public_visible", "Visible on Storefront").OnColor("success"),
						larakit.Checkbox("accepted_terms", "Enable Showcase Validation"),
					),
				).Columns(2),
				larakit.Tab("Conditional Logic",
					larakit.Toggle("enable_webhook", "Enable Outbound Webhook").OnColor("primary").Helper("Toggle off to dynamically hide dependent fields."),
					larakit.TextInput("webhook_url", "Webhook Endpoint").URL().
						VisibleWhen("enable_webhook", "true").RequiredWhen("enable_webhook", "true"),
					larakit.TextInput("webhook_secret", "Signing Secret").Copyable().
						VisibleWhen("enable_webhook", "true"),
				).Columns(1),
			),

			larakit.Fieldset("Fieldset Container",
				larakit.TextInput("compact_note", "Compact Input").SpanFull(),
			),

			larakit.Section("Aside Section Layout",
				larakit.TextInput("custom_label", "Panel Tag").Placeholder("Label in header"),
			).Description("Places heading and explanation in the left column beside the card.").Aside(),

			larakit.Section("Collapsible Notes",
				larakit.Textarea("internal_memo", "Internal Memo").Rows(2),
			).Collapsible().Collapsed(),
		))
}

func loadUIKit(context.Context) (UIKitState, error) {
	uiKitMu.Lock()
	defer uiKitMu.Unlock()
	return uiKitState, nil
}

func saveUIKit(_ context.Context, in UIKitState) (string, error) {
	uiKitMu.Lock()
	defer uiKitMu.Unlock()
	uiKitState = in
	return "UI Kit changes saved.", nil
}

// ResetUIKit restores showcase fields when the demo resets.
func ResetUIKit() {
	uiKitMu.Lock()
	defer uiKitMu.Unlock()
	uiKitState = firstUIKit
}
