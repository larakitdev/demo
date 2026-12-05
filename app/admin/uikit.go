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
	SolidBtnTone    string              `json:"solid_btn_tone"`
	SoftBtnTone     string              `json:"soft_btn_tone"`
	OutlineBtnTone  string              `json:"outline_btn_tone"`
	FulfillmentMode string              `json:"fulfillment_mode"`
	PaletteTone     []string            `json:"palette_tone"`
	AccentSwitch    bool                `json:"accent_switch"`
	RoseSwitch      bool                `json:"rose_switch"`
	FullName        string              `json:"full_name"`
	Email           string              `json:"email"`
	Website         string              `json:"website"`
	Phone           string              `json:"phone"`
	SecretKey       string              `json:"secret_key"`
	DiscountCode    string              `json:"discount_code"`
	Price           float64             `json:"price"`
	Quantity        int                 `json:"quantity"`
	RegionTag       string              `json:"region_tag"`
	BrandColor      string              `json:"brand_color"`
	RichContent     string              `json:"rich_content"`
	PlainNotes      string              `json:"plain_notes"`
	ReleaseNotes    string              `json:"release_notes"`
	WebhookPayload  string              `json:"webhook_payload"`
	VerifyCode      string              `json:"verify_code"`
	RoastTags       []string            `json:"roast_tags"`
	RoastMeta       map[string]string   `json:"roast_meta"`
	RoastLevel      string              `json:"roast_level"`
	PriceRange      []string            `json:"price_range"`
	TastingNotes    []map[string]any    `json:"tasting_notes"`
	PricingTiers    []map[string]any    `json:"pricing_tiers"`
	WizardLot       string              `json:"wizard_lot"`
	WizardOrigin    string              `json:"wizard_origin"`
	WizardRoastDate string              `json:"wizard_roast_date"`
	WizardNotify    bool                `json:"wizard_notify"`
	Category        string              `json:"category"`
	Tags            []string            `json:"tags"`
	Plan            string              `json:"plan"`
	Priority        string              `json:"priority"`
	Channels        []string            `json:"channels"`
	LaunchDate      string              `json:"launch_date"`
	WindowAt        string              `json:"window_at"`
	DailyDigestAt   string              `json:"daily_digest_at"`
	PublicVisible   bool                `json:"public_visible"`
	AcceptedTerms   bool                `json:"accepted_terms"`
	EnableWebhook   bool                `json:"enable_webhook"`
	WebhookURL      string              `json:"webhook_url"`
	WebhookSecret   string              `json:"webhook_secret"`
	InternalMemo    string              `json:"internal_memo"`
	CustomLabel     string              `json:"custom_label"`
	CompactNote     string              `json:"compact_note"`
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
		SolidBtnTone:    "medium",
		SoftBtnTone:     "indigo",
		OutlineBtnTone:  "purple",
		FulfillmentMode: "courier",
		PaletteTone:     []string{"gray", "primary", "info", "success", "warning", "danger", "indigo", "purple", "rose", "orange", "teal", "cyan"},
		AccentSwitch:    true,
		RoseSwitch:      true,
		FullName:        "Bean There Roastery",
		Email:           "design@beanthere.shop",
		Website:         "https://larakit.com",
		Phone:           "(555) 234-8910",
		DiscountCode:    "ROAST-2026",
		Price:           24.50,
		Quantity:        12,
		RegionTag:       "Istanbul",
		BrandColor:      "#0e7a4d",
		RichContent:     "<h2>Single-Origin Notes</h2><p>Smooth <strong>dark chocolate</strong> and <em>toasted hazelnut</em> finish with bright citrus acidity.</p><ul><li>Harvested at 1,850m elevation</li><li>Washed &amp; sun-dried process</li></ul><blockquote>Crafted for everyday espresso and pour-over bars.</blockquote>",
		PlainNotes:      "Auto-growing textarea for warehouse packing slips and custom kitchen notes.",
		ReleaseNotes:    "### Winter Roast Menu\n\n- **Ethiopia Yirgacheffe**: Jasmine, bergamot, and honey.\n- **Colombia Huila**: Caramel sweetness with roasted almond.",
		WebhookPayload:  "{\n  \"event\": \"order.shipped\",\n  \"carrier\": \"ups\",\n  \"notify_customer\": true\n}",
		VerifyCode:      "482910",
		RoastTags:       []string{"single-origin", "washed", "micro-lot"},
		RoastMeta:       map[string]string{"Water Temp": "93°C", "Brew Ratio": "1:16", "Grind Size": "Medium-fine"},
		RoastLevel:      "60",
		PriceRange:      []string{"20", "60"},
		TastingNotes: []map[string]any{
			{"note": "Dark chocolate", "intensity": "bold", "highlight": true},
			{"note": "Bergamot zest", "intensity": "balanced", "highlight": false},
		},
		PricingTiers: []map[string]any{
			{"tier": "Cafe Partner", "min_qty": "10", "discount": "15"},
			{"tier": "Roastery Club", "min_qty": "25", "discount": "25"},
		},
		WizardLot:       "LOT-2026-ETH",
		WizardOrigin:    "ethiopia",
		WizardRoastDate: "2026-12-12",
		WizardNotify:    true,
		Category:        "espresso",
		Tags:            []string{"single-origin", "organic"},
		Plan:            "pro",
		Priority:        "medium",
		Channels:        []string{"web", "email"},
		LaunchDate:      "2026-12-10",
		WindowAt:        "2026-12-10T09:30:00Z",
		DailyDigestAt:   "09:00:00",
		PublicVisible:   true,
		AcceptedTerms:   true,
		EnableWebhook:   true,
		WebhookURL:      "https://hooks.example.com/orders",
		WebhookSecret:   "whsec_demo_94f2a8c1",
		InternalMemo:    "Collapsible sections keep secondary settings tidy until needed.",
		CustomLabel:     "Aside headers align neatly next to their form card.",
		CompactNote:     "Compact padding reduces vertical height on dense forms.",
	}
	uiKitState = firstUIKit
)

// UIKit showcases every field type, button variant, layout container, widget, badge, and action built into Larakit.
func UIKit() *larakit.Page {
	type announceIn struct {
		Title string `json:"title"`
		Tone  string `json:"tone"`
	}
	type slideOverIn struct {
		Subject string `json:"subject"`
		Message string `json:"message"`
	}
	return larakit.NewPage("ui-kit", "UI Kit").Icon("star").Group("Showcase").
		Description("Every built-in field, button variant, 12-color tone, layout container, widget, and action in one live sandbox.").
		Actions(
			larakit.HeaderAsk("preview-toast", "Solid Primary", func(_ context.Context, in announceIn) (string, error) {
				return "Modal submitted: " + in.Title + " (" + in.Tone + ").", nil
			},
				larakit.TextInput("title", "Headline").Required().Placeholder("Summer roast launch"),
				larakit.ToggleButtons("tone", "Tone").Solid().Choices(
					larakit.Choice{Value: "primary", Label: "Primary"},
					larakit.Choice{Value: "indigo", Label: "Indigo"},
					larakit.Choice{Value: "teal", Label: "Teal"},
					larakit.Choice{Value: "rose", Label: "Rose"},
				).Colors(map[string]string{"primary": "primary", "indigo": "indigo", "teal": "teal", "rose": "rose"}).Default("indigo").Required(),
			).Icon("send").Color("primary").Solid(),
			larakit.HeaderAsk("slide-over-demo", "Slide-Over Action", func(_ context.Context, in slideOverIn) (string, error) {
				return "Slide-over submitted: " + in.Subject, nil
			},
				larakit.TextInput("subject", "Dispatch subject").Required().Placeholder("Roast batch #42"),
				larakit.Textarea("message", "Warehouse notes").Rows(3).Placeholder("Optional fulfillment instructions..."),
			).Icon("truck").Color("teal").Soft().
				SlideOver().
				ModalEyebrow("Action Modal Showcase").
				ModalDescription("SlideOver drawer with custom eyebrow, description, and submit/cancel labels.").
				ModalWidth("md").
				ModalSubmitLabel("Send Dispatch").
				ModalCancelLabel("Dismiss"),
			larakit.HeaderAction("soft-indigo", "Soft Indigo", func(context.Context) (string, error) {
				return "Triggered soft indigo button!", nil
			}).Icon("star").Color("indigo").Soft(),
			larakit.HeaderAction("outline-purple", "Outline Purple", func(context.Context) (string, error) {
				return "Triggered outline purple button!", nil
			}).Icon("tag").Color("purple").Outline(),
			larakit.HeaderAction("ghost-teal", "Ghost Teal", func(context.Context) (string, error) {
				return "Triggered ghost teal button!", nil
			}).Icon("check").Color("teal").Ghost(),
			larakit.HeaderAction("reset-kit", "Reset Showcase", func(context.Context) (string, error) {
				ResetUIKit()
				return "UI Kit values restored.", nil
			}).Icon("refresh").Color("danger").Outline().Confirm("Restore all UI Kit fields to their starting values?"),
		).
		Widgets(
			larakit.Stats("kit-overview", "Component Inventory", func(context.Context) ([]larakit.Stat, error) {
				return []larakit.Stat{
					{Label: "Field Types", Value: 21, Note: "Text, Rich, Markdown, Code, Slider, Repeater, Tags, OTP", Icon: "edit", Color: "primary"},
					{Label: "Replaceable UI Parts", Value: len(larakit.Parts), Note: "Shadcn-style component & layout overrides", Icon: "gear", Color: "indigo"},
					{Label: "Theme Tokens & Tones", Value: "33 / 12", Note: "CSS variables + 12 color tones × 5 variants", Icon: "tag", Color: "purple"},
					{Label: "Built-in Locales", Value: len(larakit.Locales), Note: "Including 5 RTL languages + vendor overrides", Icon: "globe", Color: "teal"},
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
			larakit.Section("Callout Banners",
				larakit.Grid(2,
					larakit.Callout("Info Callout").
						Description("Highlight helpful guidance, defaults, or live tips inline.").
						Icon("help").Color("info"),
					larakit.Callout("Success Callout").
						Description("Confirm completed migrations, syncs, or healthy states.").
						Icon("check").Color("success"),
					larakit.Callout("Warning Callout").
						Description("Warn operators before changing production routing or thresholds.").
						Icon("warning").Color("warning"),
					larakit.Callout("Danger Callout").
						Description("Flag destructive actions or failing downstream webhooks.").
						Icon("x").Color("danger"),
				),
			).Description("Semantic status banners in info, success, warning, and danger tones."),

			larakit.Section("Buttons, Toggle Variants & 12-Color Palette",
				larakit.ToggleButtons("solid_btn_tone", "Solid Colored Toggle Buttons").Grouped().Solid().Choices(
					larakit.Choice{Value: "low", Label: "Low"},
					larakit.Choice{Value: "medium", Label: "Medium"},
					larakit.Choice{Value: "high", Label: "High"},
					larakit.Choice{Value: "critical", Label: "Critical"},
				).Colors(map[string]string{"low": "gray", "medium": "info", "high": "warning", "critical": "rose"}),
				larakit.ToggleButtons("soft_btn_tone", "Soft Colored Toggle Buttons").Grouped().Soft().Choices(
					larakit.Choice{Value: "primary", Label: "Primary"},
					larakit.Choice{Value: "indigo", Label: "Indigo"},
					larakit.Choice{Value: "success", Label: "Success"},
					larakit.Choice{Value: "purple", Label: "Purple"},
				).Colors(map[string]string{"primary": "primary", "indigo": "indigo", "success": "success", "purple": "purple"}),
				larakit.ToggleButtons("outline_btn_tone", "Outline Colored Toggle Buttons").Grouped().Outline().Choices(
					larakit.Choice{Value: "cyan", Label: "Cyan"},
					larakit.Choice{Value: "purple", Label: "Purple"},
					larakit.Choice{Value: "teal", Label: "Teal"},
					larakit.Choice{Value: "orange", Label: "Orange"},
				).Colors(map[string]string{"cyan": "cyan", "purple": "purple", "teal": "teal", "orange": "orange"}),
				larakit.ToggleButtons("fulfillment_mode", "Full-Width Toggle Buttons with Icons").FullWidth().Solid().Choices(
					larakit.Choice{Value: "pickup", Label: "Cafe Pickup", Icon: "home"},
					larakit.Choice{Value: "courier", Label: "Local Courier", Icon: "truck"},
					larakit.Choice{Value: "shipping", Label: "Express Shipping", Icon: "send"},
				).Colors(map[string]string{"pickup": "teal", "courier": "indigo", "shipping": "primary"}),
				larakit.ToggleButtons("palette_tone", "All 12 Built-in Color Tones (Multi-Toggle)").Multiple().Size("sm").Solid().Columns(4).Choices(
					larakit.Choice{Value: "gray", Label: "Gray"},
					larakit.Choice{Value: "primary", Label: "Primary"},
					larakit.Choice{Value: "info", Label: "Info"},
					larakit.Choice{Value: "success", Label: "Success"},
					larakit.Choice{Value: "warning", Label: "Warning"},
					larakit.Choice{Value: "danger", Label: "Danger"},
					larakit.Choice{Value: "indigo", Label: "Indigo"},
					larakit.Choice{Value: "purple", Label: "Purple"},
					larakit.Choice{Value: "rose", Label: "Rose"},
					larakit.Choice{Value: "orange", Label: "Orange"},
					larakit.Choice{Value: "teal", Label: "Teal"},
					larakit.Choice{Value: "cyan", Label: "Cyan"},
				).Colors(map[string]string{
					"gray": "gray", "primary": "primary", "info": "info", "success": "success",
					"warning": "warning", "danger": "danger", "indigo": "indigo", "purple": "purple",
					"rose": "rose", "orange": "orange", "teal": "teal", "cyan": "cyan",
				}),
				larakit.Grid(2,
					larakit.Toggle("accent_switch", "Indigo Accent Switch").OnColor("indigo"),
					larakit.Toggle("rose_switch", "Rose Alert Switch").OnColor("rose"),
				),
			).Description("Compare Solid, Soft, Outline, FullWidth icon toggles, and the 12-tone color palette.").Columns(2),

			larakit.Section("Tags, KeyValue, Sliders & One-Time Code",
				larakit.TagsInput("roast_tags", "Tags Input (Suggestions & Limits)").
					Separator(",").
					Suggestions("single-origin", "espresso", "washed", "natural", "decaf", "micro-lot").
					MinItems(1).
					MaxItems(6).
					Tone("indigo").
					Placeholder("Type or pick a tag...").
					Helper("Supports delimiter commit, suggestions, min/max limits, and color tone."),
				larakit.OneTimeCode("verify_code", "One-Time Code (6-Digit OTP)").
					Length(6).
					Numeric().
					Helper("Segmented 6-digit verification input."),
				larakit.Slider("roast_level", "Single Slider (With Marks)").
					Min(0).
					Max(100).
					Step(10).
					Marks().
					Tone("orange").
					Helper("Single-handle numeric slider with step marks."),
				larakit.Slider("price_range", "Range Slider (Dual-Handle & Marks)").
					Min(10).
					Max(100).
					Step(10).
					Range().
					Marks().
					Tone("teal").
					Helper("Dual-handle range selector with tick marks."),
				larakit.KeyValue("roast_meta", "KeyValue Pairs (Editable & Reorderable)").
					KeyLabel("Parameter").
					ValueLabel("Target").
					KeyPlaceholder("e.g. Water Temp").
					ValuePlaceholder("e.g. 93°C").
					AddLabel("Add parameter").
					Reorderable().
					SpanFull(),
			).Description("Structured tag, key-value, slider, and verification inputs.").Columns(2),

			larakit.Section("Repeaters (Card Mode & Table Mode)",
				larakit.Repeater("tasting_notes", "Tasting Notes (Card Repeater)",
					larakit.TextInput("note", "Flavor note").Required(),
					larakit.Select("intensity", "Intensity").Choices(
						larakit.Choice{Value: "subtle", Label: "Subtle"},
						larakit.Choice{Value: "balanced", Label: "Balanced"},
						larakit.Choice{Value: "bold", Label: "Bold"},
					),
					larakit.Toggle("highlight", "Featured").OnColor("primary"),
				).
					MinItems(1).
					MaxItems(5).
					AddLabel("Add tasting note").
					ItemLabel("note").
					Collapsible().
					Cloneable().
					Reorderable().
					Columns(3),
				larakit.Repeater("pricing_tiers", "Wholesale Tiers (Table Repeater)",
					larakit.TextInput("tier", "Tier name").Required(),
					larakit.TextInput("min_qty", "Min Qty").Integer().Min(1),
					larakit.TextInput("discount", "Discount %").Numeric().Min(0).Max(100),
				).
					Table().
					MinItems(1).
					MaxItems(5).
					AddLabel("Add tier").
					Reorderable(),
			).Description("Compare collapsible/cloneable card repeaters with compact Table() repeaters."),

			larakit.Section("Multi-Step Wizard",
				larakit.Wizard(
					larakit.Step("Roast Profile",
						larakit.TextInput("wizard_lot", "Lot Code").Required().Placeholder("LOT-2026-ETH"),
						larakit.Select("wizard_origin", "Origin").Choices(
							larakit.Choice{Value: "ethiopia", Label: "Ethiopia", Icon: "globe"},
							larakit.Choice{Value: "colombia", Label: "Colombia", Icon: "globe"},
							larakit.Choice{Value: "kenya", Label: "Kenya", Icon: "globe"},
						),
					).Description("Choose green coffee lot and origin.").Icon("package").Badge("1").BadgeColor("primary").Columns(2),
					larakit.Step("Schedule & Dispatch",
						larakit.DatePicker("wizard_roast_date", "Roast Date"),
						larakit.Toggle("wizard_notify", "Notify subscribers").OnColor("success"),
					).Description("Plan roast batch timing and alerts.").Icon("calendar").Badge("2").BadgeColor("info").Columns(2),
				).Skippable(),
			).Description("Skippable multi-step wizard with icons, descriptions, and step badges."),

			larakit.Section("Rich, Markdown & Code Editors",
				larakit.RichEditor("rich_content", "Rich Text Editor").
					Placeholder("Write formatted prose with headings, lists, links, quotes, or code...").
					Helper("Sanitizes pasted HTML and exports clean semantic markup."),
				larakit.MarkdownEditor("release_notes", "Markdown Editor").
					MinHeight(140).
					MaxHeight(320).
					Helper("Live Markdown formatting toolbar with configurable min/max height."),
				larakit.CodeEditor("webhook_payload", "Code Editor (JSON)").
					Language("json").
					Wrap().
					Rows(7).
					Helper("Syntax-highlighted code editor with line wrapping."),
				larakit.Textarea("plain_notes", "Textarea (Autosize)").Rows(3).Autosize(),
			).Description("Prose, Markdown, code, and plain-text editing controls."),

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
