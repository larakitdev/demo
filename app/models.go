// Package app is Larakit Shop: an admin panel for a small online store, with orders, products,
// reviews, coupons, a blog and the team. People sign in with the demo account, which the login
// page fills in. As a public demo, it resets its data every hour and limits what visitors may add.
package app

import (
	"context"
	"time"

	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/model"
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
	ID   int64
	Name string
}

type Brand struct {
	ID      int64
	Name    string
	Country string
	Website string
}

// User is a member of the shop's team, who signs in to the panel.
type User struct {
	ID            int64
	Name          string
	Email         string
	Role          string
	Password      string  `json:"-"`
	RememberToken *string `json:"-"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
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
	Tracking   string
	Note       string
	PlacedAt   time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time

	Customer *Customer `model:"belongs_to"`
}

// The steps of an order, in order.
var statuses = []larakit.Choice{
	{Value: "pending", Label: "Pending", Description: "Waiting for payment"},
	{Value: "paid", Label: "Paid", Description: "Ready to pack and ship"},
	{Value: "shipped", Label: "Shipped", Description: "On its way"},
	{Value: "delivered", Label: "Delivered"},
	{Value: "cancelled", Label: "Cancelled"},
}

var statusColors = map[string]string{"pending": "warning", "paid": "info", "shipped": "primary", "delivered": "success", "cancelled": "gray"}

var countries = []string{"Germany", "France", "Netherlands", "Spain", "Turkey", "United Kingdom", "United States"}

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
		rule.Field(&f.Country, rule.In(countries...)),
	)
}

func (in CustomerInput) fill(c *Customer) {
	c.Name, c.Email, c.Phone, c.City, c.Country = in.Name, in.Email, in.Phone, in.City, in.Country
}

type CategoryInput struct {
	Name string `json:"name"`
}

func (f *CategoryInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(60), rule.Unique("categories", "name")))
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
	)
}

type OrderInput struct {
	CustomerID int64   `json:"customer_id"`
	Status     string  `json:"status"`
	Total      float64 `json:"total"`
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

// ShipInput is what "Mark as shipped" asks for.
type ShipInput struct {
	Tracking string `json:"tracking"`
}

func (f *ShipInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Tracking, rule.Required, rule.Max(40)))
}

func addCategory(ctx context.Context, in CategoryInput) (larakit.Choice, error) {
	if !room[Category](ctx) {
		return larakit.Choice{}, errFull
	}
	c := Category{Name: in.Name}
	err := model.Create(ctx, &c)
	return larakit.Choice{Value: c.ID, Label: c.Name}, err
}

func addCustomer(ctx context.Context, in CustomerInput) (larakit.Choice, error) {
	if !room[Customer](ctx) {
		return larakit.Choice{}, errFull
	}
	var c Customer
	in.fill(&c)
	err := model.Create(ctx, &c)
	return larakit.Choice{Value: c.ID, Label: c.Name}, err
}

type BrandInput struct {
	Name    string `json:"name"`
	Country string `json:"country"`
	Website string `json:"website"`
}

func (f *BrandInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60), rule.Unique("brands", "name")),
		rule.Field(&f.Country, rule.Max(60)),
		rule.Field(&f.Website, rule.Max(120)),
	)
}

// The steps of a review: a new one waits until someone reads it.
var reviewStatuses = []larakit.Choice{
	{Value: "pending", Label: "Waiting"},
	{Value: "approved", Label: "Approved"},
	{Value: "rejected", Label: "Rejected"},
}

var reviewColors = map[string]string{"pending": "warning", "approved": "success", "rejected": "danger"}

// stars shows a rating of 1 to 5.
var stars = map[string]string{"1": "★☆☆☆☆", "2": "★★☆☆☆", "3": "★★★☆☆", "4": "★★★★☆", "5": "★★★★★"}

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

var postStatuses = []larakit.Choice{
	{Value: "draft", Label: "Draft"},
	{Value: "scheduled", Label: "Scheduled"},
	{Value: "published", Label: "Published"},
}

var postColors = map[string]string{"draft": "gray", "scheduled": "info", "published": "success"}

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

func addBrand(ctx context.Context, in BrandInput) (larakit.Choice, error) {
	if !room[Brand](ctx) {
		return larakit.Choice{}, errFull
	}
	b := Brand{Name: in.Name, Country: in.Country, Website: in.Website}
	err := model.Create(ctx, &b)
	return larakit.Choice{Value: b.ID, Label: b.Name}, err
}
