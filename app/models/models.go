package models

import (
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type Customer struct {
	ID        int64
	Name      string
	Email     string
	Phone     string
	City      string
	Country   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Category struct {
	ID       int64
	Name     string
	Position int64
}

type Brand struct {
	ID      int64
	Name    string
	Country string
	Website string
}

// User is a member of the shop's team, who signs in to the panel.
type User struct {
	ID    int64
	Name  string
	Email string
	// Role is the role the demo gives the person when it starts over. The roles themselves are kept by
	// Larakit, and the Roles screen and the Team's form change them.
	Role          string
	Password      string  `json:"-"`
	RememberToken *string `json:"-"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// AuthIdentifier, AuthPassword and AuthRememberToken make User the auth.Authenticatable that signs in.
func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

type Review struct {
	ID         int64
	ProductID  int64
	CustomerID int64
	Rating     int64
	Title      string
	Body       string
	Status     string
	CreatedAt  time.Time
	UpdatedAt  time.Time

	Product  *Product  `model:"belongs_to"`
	Customer *Customer `model:"belongs_to"`
}

type Coupon struct {
	ID        int64
	Code      string
	Kind      string
	Amount    float64
	Uses      int64
	MaxUses   int64
	Active    bool
	ExpiresAt *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Post struct {
	ID          int64
	UserID      int64
	Title       string
	Excerpt     string
	Body        string
	Status      string
	Featured    bool
	PublishedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time

	User *User `model:"belongs_to"`
}

type Product struct {
	ID          int64
	CategoryID  int64
	Name        string
	SKU         string
	Description string
	BrandID     int64
	Price       float64
	Stock       int64
	Active      bool
	Image       string
	Variants    db.JSON[[]Variant]
	CreatedAt   time.Time
	UpdatedAt   time.Time

	Category *Category `model:"belongs_to"`
	Brand    *Brand    `model:"belongs_to"`
}

type Order struct {
	ID         int64
	Number     string
	CustomerID int64
	Status     string
	Total      float64
	Express    bool
	GiftWrap   bool
	Tracking   string
	Note       string
	PlacedAt   time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time

	Customer *Customer   `model:"belongs_to"`
	Items    []OrderItem `model:"has_many"`
}

type OrderItem struct {
	ID        int64
	OrderID   int64
	ProductID int64
	SKU       string
	Name      string
	Quantity  int64
	Price     float64
	Position  int64

	Order   *Order   `model:"belongs_to"`
	Product *Product `model:"belongs_to"`
}

var Countries = []string{"Germany", "France", "Netherlands", "Spain", "Turkey", "United Kingdom", "United States"}

type CustomerInput struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	City    string `json:"city"`
	Country string `json:"country"`
}

func (f *CustomerInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(150)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.City, rule.Max(60)),
		rule.Field(&f.Country, rule.In(Countries...)),
	)
}

func (in CustomerInput) Fill(c *Customer) {
	c.Name, c.Email, c.Phone, c.City, c.Country = in.Name, in.Email, in.Phone, in.City, in.Country
}

type CategoryInput struct {
	Name string `json:"name"`
}

// Rules leave out that the name is unique: the table's index says so, and the panel shows it under the field.
func (f *CategoryInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(60)))
}

type ProductInput struct {
	Name        string  `json:"name"`
	SKU         string  `json:"sku"`
	CategoryID  int64   `json:"category_id"`
	BrandID     int64   `json:"brand_id"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int64   `json:"stock"`
	Active      bool    `json:"active"`
	Image       string  `json:"image"`
	// Each variant is checked with Variant's rules; an error names its place, as variants.0.sku.
	Variants []Variant `json:"variants"`
}

// Variant is a size or a pack of a product, with its own code and stock. The form edits them as a repeater.
type Variant struct {
	SKU   string `json:"sku"`
	Size  string `json:"size"`
	Stock int64  `json:"stock"`
}

func (v *Variant) Rules() validation.Rules {
	return validation.For(v,
		rule.Field(&v.SKU, rule.Required, rule.Max(40)),
		rule.Field(&v.Size, rule.Required, rule.Max(40)),
		rule.Field(&v.Stock, rule.Between[int64](0, 100000)),
	)
}

func (f *ProductInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.SKU, rule.Required, rule.Max(40)),
		rule.Field(&f.CategoryID, rule.Required, rule.Exists("categories", "id")),
		rule.Field(&f.BrandID, rule.Required, rule.Exists("brands", "id")),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Price, rule.Between(0, 100000.0)),
		rule.Field(&f.Stock, rule.Between[int64](0, 100000)),
		rule.Field(&f.Image, rule.Max(255)),
		rule.Field(&f.Variants, rule.Max(10)),
	)
}

type OrderInput struct {
	CustomerID int64   `json:"customer_id"`
	Status     string  `json:"status"`
	Total      float64 `json:"total"`
	Express    bool    `json:"express"`
	GiftWrap   bool    `json:"gift_wrap"`
	Tracking   string  `json:"tracking"`
	Note       string  `json:"note"`
}

func (f *OrderInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomerID, rule.Required, rule.Exists("customers", "id")),
		rule.Field(&f.Status, rule.Required, rule.In("pending", "paid", "shipped", "delivered", "cancelled")),
		rule.Field(&f.Total, rule.Between(0, 1000000.0)),
		rule.Field(&f.Tracking, rule.Max(40)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

type OrderItemInput struct {
	OrderID   *int64  `json:"order_id"`
	ProductID int64   `json:"product_id"`
	SKU       string  `json:"sku"`
	Name      string  `json:"name"`
	Quantity  int64   `json:"quantity"`
	Price     float64 `json:"price"`
}

func (f *OrderItemInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, rule.Exists("products", "id")),
		rule.Field(&f.SKU, rule.Required, rule.Max(40)),
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Quantity, rule.Required, rule.Between[int64](1, 1000)),
		rule.Field(&f.Price, rule.Between(0, 100000.0)),
	)
}

// ShipInput is what "Mark as shipped" asks for.
type ShipInput struct {
	Tracking string `json:"tracking"`
}

func (f *ShipInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Tracking, rule.Required, rule.Max(40)))
}

type BrandInput struct {
	Name    string `json:"name"`
	Country string `json:"country"`
	Website string `json:"website"`
}

// Rules leave out that the name is unique, as those of CategoryInput do.
func (f *BrandInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Country, rule.Max(60)),
		rule.Field(&f.Website, rule.Max(120)),
	)
}

type ReviewInput struct {
	Status string `json:"status"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

func (f *ReviewInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In("pending", "approved", "rejected")),
		rule.Field(&f.Title, rule.Required, rule.Max(120)),
		rule.Field(&f.Body, rule.Max(2000)),
	)
}

type CouponInput struct {
	Code      string     `json:"code" transform:"uppercase"`
	Kind      string     `json:"kind"`
	Amount    float64    `json:"amount"`
	MaxUses   int64      `json:"max_uses"`
	Active    bool       `json:"active"`
	ExpiresAt *time.Time `json:"expires_at"`
}

func (f *CouponInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(24), rule.AlphaDash),
		rule.Field(&f.Kind, rule.Required, rule.In("percent", "fixed")),
		rule.Field(&f.Amount, rule.Between(0, 1000.0)),
		rule.Field(&f.MaxUses, rule.Between[int64](0, 100000)),
	)
}

type PostInput struct {
	Title       string     `json:"title"`
	UserID      int64      `json:"user_id"`
	Excerpt     string     `json:"excerpt"`
	Body        string     `json:"body"`
	Status      string     `json:"status"`
	Featured    bool       `json:"featured"`
	PublishedAt *time.Time `json:"published_at"`
}

func (f *PostInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(160)),
		rule.Field(&f.UserID, rule.Required, rule.Exists("users", "id")),
		rule.Field(&f.Excerpt, rule.Max(300)),
		rule.Field(&f.Body, rule.Max(20000)),
		rule.Field(&f.Status, rule.Required, rule.In("draft", "scheduled", "published")),
	)
}

// DemoEmail is the demo account, which the login page fills in. It may do everything.
const DemoEmail = "demo@larakit.dev"

// TeamInput is what the Team's form saves of a person: nothing. Their roles are saved by the panel, and their
// name and email can't be changed in the demo.
type TeamInput struct{}

func (f *TeamInput) Rules() validation.Rules { return validation.For(f) }
