package app

import (
	"context"
	"fmt"
	"io/fs"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/larakitdev/demo/app/admin"
	"github.com/larakitdev/demo/app/models"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/schema"
	"go.laravel.com/web"
)

// Options is the whole application. LARAKIT_FORM=dialog or drawer shows forms over the table instead
// of on pages of their own.
func Options() laravel.Options {
	pages, _ := fs.Sub(views, "views")
	options := laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver, postgres.Driver, mysql.Driver},
		Migrations: Migrations,
		Views:      pages,
		Routes:     laravel.Routes{Web: routes},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[models.User]{}, web.MiddlewareFunc(limitWrites))
			// Larakit 0.5 draws its screens as Inertia pages in the app's own frontend (resources/js).
			m.Web.Append(inertia.Middleware{})
			// Behind a web server, the visitor's address comes from it: LARAKIT_DEMO_PROXIES=127.0.0.1.
			if proxies := os.Getenv("LARAKIT_DEMO_PROXIES"); proxies != "" {
				m.Proxies = strings.Split(proxies, ",")
			}
		},
		Packages: []laravel.Package{admin.Panel()},
	}
	if every, err := time.ParseDuration(resetEvery()); err == nil && every > 0 {
		options.Ticks = []laravel.Tick{{
			Name: "reset-demo", Every: every,
			When: func(host laravel.Host) bool { return host.IsServer() },
			Run:  reset,
		}}
	}
	return options
}

var Migrations = []db.Migration{
	{Name: "2026_12_04_000001_create_shop_tables", Run: func(ctx context.Context) error {
		for _, table := range []struct {
			name string
			make func(t *schema.Blueprint)
		}{
			{"users", func(t *schema.Blueprint) {
				t.ID()
				t.String("name")
				t.String("email").Unique()
				t.String("role").Default("")
				t.String("password")
				t.RememberToken()
				t.Timestamps()
			}},
			{"customers", func(t *schema.Blueprint) {
				t.ID()
				t.String("name").Index()
				t.String("email")
				t.String("phone").Default("")
				t.String("city").Default("")
				t.String("country").Default("").Index()
				t.Timestamps()
			}},
			{"categories", func(t *schema.Blueprint) { t.ID(); t.String("name").Unique(); t.BigInteger("position").Default(0) }},
			{"brands", func(t *schema.Blueprint) {
				t.ID()
				t.String("name").Unique()
				t.String("country").Default("")
				t.String("website").Default("")
			}},
			{"products", func(t *schema.Blueprint) {
				t.ID()
				t.ForeignID("category_id").Index()
				t.ForeignID("brand_id").Index()
				t.String("name").Index()
				t.String("sku")
				t.Text("description")
				t.Double("price").Default(0)
				t.BigInteger("stock").Default(0).Index()
				t.Boolean("active").Default(true)
				t.String("image").Default("")
				t.JSON("variants").Default("[]")
				t.Timestamps()
			}},
			{"orders", func(t *schema.Blueprint) {
				t.ID()
				t.String("number").Unique()
				t.ForeignID("customer_id").Index()
				t.String("status").Index()
				t.Double("total").Default(0)
				t.Boolean("express").Default(false)
				t.Boolean("gift_wrap").Default(false)
				t.String("tracking").Default("")
				t.Text("note")
				t.Timestamp("placed_at").Index()
				t.Timestamps()
			}},
			{"reviews", func(t *schema.Blueprint) {
				t.ID()
				t.ForeignID("product_id").Index()
				t.ForeignID("customer_id").Index()
				t.BigInteger("rating").Default(5)
				t.String("title")
				t.Text("body")
				t.String("status").Index()
				t.Timestamps()
			}},
			{"coupons", func(t *schema.Blueprint) {
				t.ID()
				t.String("code").Unique()
				t.String("kind")
				t.Double("amount").Default(0)
				t.BigInteger("uses").Default(0)
				t.BigInteger("max_uses").Default(0)
				t.Boolean("active").Default(true)
				t.Timestamp("expires_at").Nullable()
				t.Timestamps()
			}},
			{"posts", func(t *schema.Blueprint) {
				t.ID()
				t.ForeignID("user_id").Index()
				t.String("title")
				t.String("excerpt").Default("")
				t.Text("body")
				t.String("status").Index()
				t.Boolean("featured").Default(false)
				t.Timestamp("published_at").Nullable().Index()
				t.Timestamps()
			}},
		} {
			if err := schema.Create(ctx, table.name, table.make); err != nil {
				return err
			}
		}
		return nil
	}},
	{Name: "2026_12_04_000002_fill_shop_tables", Run: fill},
	{Name: "2026_12_05_000003_order_items_and_category_position", Run: upgradeShopTables},
	{Name: "2026_12_05_000004_start_roles", Run: startRoles},
	// The queue keeps its jobs here, such as the emails it sends later.
	{Name: "2026_12_05_000005_create_jobs_table", Run: queue.CreateTables},
	// The sizes and packs of a product, which its form edits as a repeater.
	// A database made before them gets the column here; a new one has it from the start, as the products the
	// shop is filled with are written with every column of the model.
	{Name: "2026_12_06_000006_add_product_variants", Run: func(ctx context.Context) error {
		if has, err := schema.HasColumn(ctx, "products", "variants"); err != nil || has {
			return err
		}
		return schema.Alter(ctx, "products", func(t *schema.Blueprint) { t.JSON("variants").Default("[]") })
	}},
}

// startRoles lets the people of the login page sign in, and gives everyone their role.
func startRoles(ctx context.Context) error {
	password, err := hash.Make(ctx, demoPassword)
	if err != nil {
		return err
	}
	for _, person := range others {
		if _, err := db.Table("users").WhereEq("email", person.Email).Update(ctx, db.Values{"password": password}); err != nil {
			return err
		}
	}
	return admin.StartRoles(ctx)
}

var (
	firstNames = []string{"Emma", "Liam", "Sofia", "Noah", "Mia", "Lucas", "Elif", "Mehmet", "Chloé", "Hugo", "Lena", "Jonas", "Lucía", "Mateo", "Ava", "James", "Zeynep", "Can", "Sanne", "Daan", "Olivia", "Ethan", "Ayşe", "Emre", "Léa", "Paul", "Hanna", "Felix", "Isabel", "Diego"}
	lastNames  = []string{"Müller", "Martin", "de Vries", "García", "Yılmaz", "Smith", "Dubois", "Schmidt", "Jansen", "López", "Kaya", "Brown", "Bernard", "Weber", "Demir", "Taylor", "Wilson", "Fischer", "Bakker", "Moreau", "Şahin", "Clark"}
	cities     = map[string][]string{
		"Germany": {"Berlin", "Hamburg", "Munich", "Cologne"}, "France": {"Paris", "Lyon", "Bordeaux"}, "Netherlands": {"Amsterdam", "Utrecht", "Rotterdam"},
		"Spain": {"Madrid", "Valencia", "Barcelona"}, "Turkey": {"İstanbul", "İzmir", "Ankara"}, "United Kingdom": {"London", "Leeds", "Bristol"},
		"United States": {"New York", "Austin", "Seattle", "Chicago"},
	}
	brands = []models.Brand{
		{Name: "Larakit Roasters", Country: "Netherlands", Website: "https://github.com/larakitdev/larakit"},
		{Name: "Hario", Country: "Japan", Website: "hario.example"},
		{Name: "Fellow", Country: "United States", Website: "fellow.example"},
		{Name: "Bodum", Country: "Denmark", Website: "bodum.example"},
		{Name: "Comandante", Country: "Germany", Website: "comandante.example"},
		{Name: "Acme Tea Co.", Country: "United Kingdom", Website: "acmetea.example"},
		{Name: "Stoneware Studio", Country: "Portugal", Website: "stoneware.example"},
		{Name: "Timemore", Country: "China", Website: "timemore.example"},
	}
	catalog = map[string][]struct {
		name  string
		brand int
		price float64
	}{
		"Coffee": {{"House Blend Beans, 1 kg", 0, 24.90}, {"Ethiopia Yirgacheffe, 250 g", 0, 14.50}, {"Decaf Colombia, 500 g", 0, 16.00},
			{"Espresso Roast, 1 kg", 0, 26.50}, {"Kenya AA, 250 g", 0, 15.90}, {"Brazil Santos, 1 kg", 0, 21.00}, {"Guatemala Huehuetenango, 250 g", 0, 15.50}},
		"Brewing": {{"V60 Dripper", 1, 29.00}, {"Stagg Gooseneck Kettle", 2, 89.00}, {"Paper Filters, 100 pcs", 1, 6.90}, {"French Press, 1 l", 3, 34.00},
			{"C40 Hand Grinder", 4, 249.00}, {"Ode Brew Grinder", 2, 345.00}, {"Cold Brew Bottle", 1, 32.00}, {"Chemex, 6 cups", 3, 49.00}},
		"Tea": {{"Sencha Green Tea, 100 g", 5, 12.00}, {"Earl Grey, 100 g", 5, 9.50}, {"Chamomile, 50 g", 5, 7.00},
			{"Masala Chai, 100 g", 5, 11.00}, {"Matcha, 30 g", 5, 24.00}},
		"Mugs & Cups": {{"Stoneware Mug, Sand", 6, 18.00}, {"Double-wall Glass, 2 pcs", 3, 22.00}, {"Travel Tumbler", 2, 27.50},
			{"Espresso Cups, 4 pcs", 6, 32.00}, {"Latte Bowl, Moss", 6, 21.00}},
		"Gift Sets": {{"Morning Ritual Box", 0, 69.00}, {"Tea Lover's Set", 5, 45.00}, {"Gift Card $50", 0, 50.00}, {"Pour-over Starter Kit", 1, 79.00}},
		"Accessories": {{"Barista Scale", 7, 49.00}, {"Milk Frother", 3, 39.00}, {"Cleaning Tablets, 60 pcs", 0, 11.00},
			{"Knock Box", 7, 29.00}, {"Tamper, 58 mm", 7, 35.00}},
	}
	team = []models.User{
		{Name: "Demo Admin", Email: demoEmail, Role: "admin"},
		{Name: "Selin Aydın", Email: "selin@shop.test", Role: "admin"},
		{Name: "Tom Becker", Email: "tom@shop.test", Role: "editor"},
		{Name: "Marta Ruiz", Email: "marta@shop.test", Role: "support"},
		{Name: "Jules Laurent", Email: "jules@shop.test", Role: "editor"},
		{Name: "Noor Visser", Email: "noor@shop.test", Role: "support"},
	}
	reviewTitles = map[int64][]string{
		5: {"Best coffee I've had at home", "Exactly as described", "Perfect gift", "Will order again", "Lovely quality"},
		4: {"Very good", "Great, but shipping was slow", "Nice, a little pricey", "Does the job well"},
		3: {"It's okay", "Average", "Not what I expected"},
		2: {"Arrived damaged", "Too bitter for me"},
		1: {"Never arrived", "Broke after a week"},
	}
	postTitles = []string{
		"How to dial in your espresso", "Pour-over in five steps", "Our new Kenya AA has landed", "Why grind size matters",
		"Cold brew for beginners", "Meet the farmers behind our Ethiopia", "The perfect cup of chai", "Choosing a hand grinder",
		"Water: the forgotten ingredient", "Five gifts for coffee lovers", "Storing your beans the right way", "Matcha at home",
		"A guide to roast levels", "Behind the scenes at the roastery", "Decaf that tastes like coffee", "Our autumn tea collection",
		"French press vs. pour-over", "Latte art for the rest of us", "What is a natural process coffee?", "Brewing for a crowd",
		"The story of our stoneware mugs", "Coffee and chocolate pairings", "Sustainable packaging, finally", "Our year in coffee",
	}
	// plain makes names fit in an email address.
	plain         = strings.NewReplacer(" ", "", "ü", "u", "é", "e", "í", "i", "ı", "i", "ç", "c", "ş", "s", "Ş", "s", "ğ", "g", "ö", "o", "ó", "o", "á", "a", "ñ", "n", "'", "")
	categoryOrder = []string{"Coffee", "Brewing", "Tea", "Mugs & Cups", "Gift Sets", "Accessories"}
)

// fill makes a shop that has run for a year: the same data on every machine.
func fill(ctx context.Context) error {
	r := rand.New(rand.NewPCG(2026, 12))
	now := time.Now().UTC().Truncate(time.Minute)
	ago := func(days float64) time.Time { return now.Add(-time.Duration(days * float64(24*time.Hour))) }

	// The team stays when the demo starts over, so that people stay signed in.
	members, err := model.Query[models.User]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	if len(members) == 0 {
		for i, u := range team {
			password := demoPassword
			if u.Email != demoEmail {
				password = fmt.Sprint(r.Uint64()) // Only the demo account and the people of the login page sign in.
			}
			if u.Password, err = hash.Make(ctx, password); err != nil {
				return err
			}
			u.CreatedAt = ago(float64(400 - i*40))
			u.UpdatedAt = u.CreatedAt
			members = append(members, u)
		}
		if err := model.CreateMany(ctx, members); err != nil {
			return err
		}
	}

	// Customers join through the year, a few more each month.
	var customers []models.Customer
	used := map[string]bool{}
	for i := 0; len(customers) < 220; i++ {
		first, last := firstNames[r.IntN(len(firstNames))], lastNames[r.IntN(len(lastNames))]
		if used[first+last] {
			continue
		}
		used[first+last] = true
		country := models.Countries[r.IntN(len(models.Countries))]
		c := models.Customer{
			Name: first + " " + last, Email: plain.Replace(strings.ToLower(fmt.Sprintf("%s.%s@example.com", first, last))),
			Phone: fmt.Sprintf("+%d %03d %04d", 30+r.IntN(60), r.IntN(1000), r.IntN(10000)), Country: country,
			City: cities[country][r.IntN(len(cities[country]))], CreatedAt: ago(365 * (1 - math.Sqrt(r.Float64()))),
		}
		c.UpdatedAt = c.CreatedAt
		customers = append(customers, c)
	}
	slices.SortFunc(customers, func(a, b models.Customer) int { return a.CreatedAt.Compare(b.CreatedAt) })
	if err := model.CreateMany(ctx, customers); err != nil {
		return err
	}

	madeBrands := slices.Clone(brands)
	if err := model.CreateMany(ctx, madeBrands); err != nil {
		return err
	}
	var products []models.Product
	for i, name := range categoryOrder {
		c := models.Category{Name: name, Position: int64(i + 1)}
		if err := model.Create(ctx, &c); err != nil {
			return err
		}
		for _, item := range catalog[name] {
			products = append(products, models.Product{
				CategoryID: c.ID, BrandID: madeBrands[item.brand].ID, Name: item.name, Price: item.price, Active: r.IntN(12) > 0,
				SKU:         fmt.Sprintf("%s-%03d", strings.ToUpper(name[:3]), 100+len(products)),
				Description: "A favourite of our regulars. Ships within two working days.",
				Stock:       int64([]int{0, 3, 7, 12, 25, 40, 64, 120, 180}[r.IntN(9)]),
				CreatedAt:   ago(380), UpdatedAt: ago(float64(r.IntN(30))),
			})
		}
	}
	if err := model.CreateMany(ctx, products); err != nil {
		return err
	}

	// Orders: more each month as the shop grows, more at the weekend and in December.
	var orders []models.Order
	for day := 364; day >= 0; day-- {
		when := ago(float64(day))
		perDay := 2.2 + 3.2*float64(365-day)/365
		switch when.Weekday() {
		case time.Saturday, time.Sunday:
			perDay *= 1.35
		case time.Monday:
			perDay *= 0.8
		}
		if when.Month() == time.December || when.Month() == time.November && when.Day() > 20 {
			perDay *= 1.6
		}
		for range int(perDay + r.Float64()*2 - 0.5) {
			age := float64(day) + r.Float64()
			// Only people who were customers by then.
			joined, _ := slices.BinarySearchFunc(customers, ago(age), func(c models.Customer, t time.Time) int { return c.CreatedAt.Compare(t) })
			customer := customers[r.IntN(max(joined, 8))]
			// Old orders have arrived; new ones are on their way or not paid yet.
			status := "delivered"
			switch {
			case r.IntN(25) == 0:
				status = "cancelled"
			case age < 1.5:
				status = []string{"pending", "pending", "paid"}[r.IntN(3)]
			case age < 4:
				status = []string{"paid", "shipped", "shipped"}[r.IntN(3)]
			case age < 8:
				status = []string{"shipped", "delivered"}[r.IntN(2)]
			}
			total := 0.0
			for range 1 + r.IntN(3) {
				total += products[r.IntN(len(products))].Price * float64(1+r.IntN(2))
			}
			o := models.Order{
				Number: fmt.Sprintf("ORD-%d", 10001+len(orders)), CustomerID: customer.ID, Status: status,
				Total: float64(int(total*100)) / 100, Express: r.IntN(4) == 0, GiftWrap: r.IntN(6) == 0, PlacedAt: ago(age),
			}
			if status == "shipped" || status == "delivered" {
				o.Tracking = fmt.Sprintf("1Z%06d%08d", r.IntN(1000000), r.IntN(100000000))
			}
			o.CreatedAt, o.UpdatedAt = o.PlacedAt, o.PlacedAt
			orders = append(orders, o)
		}
	}
	if err := model.CreateMany(ctx, orders); err != nil {
		return err
	}

	var reviews []models.Review
	for range 340 {
		rating := []int64{5, 5, 5, 5, 4, 4, 4, 3, 3, 2, 1}[r.IntN(11)]
		titles := reviewTitles[rating]
		age := 300 * r.Float64() * r.Float64()
		status := "approved"
		switch {
		case age < 6:
			status = "pending"
		case rating == 1 && r.IntN(2) == 0:
			status = "rejected"
		}
		v := models.Review{
			ProductID: products[r.IntN(len(products))].ID, CustomerID: customers[r.IntN(len(customers))].ID,
			Rating: rating, Title: titles[r.IntN(len(titles))], Status: status,
			Body:      "I ordered this a few weeks ago and have used it every day since. " + titles[r.IntN(len(titles))] + ".",
			CreatedAt: ago(age),
		}
		v.UpdatedAt = v.CreatedAt
		reviews = append(reviews, v)
	}
	if err := model.CreateMany(ctx, reviews); err != nil {
		return err
	}

	var coupons []models.Coupon
	for i, code := range []string{"WELCOME10", "SPRING15", "SUMMER20", "AUTUMN15", "BLACKFRIDAY", "XMAS25", "FREESHIP", "LOYAL5",
		"NEWSLETTER", "VIP30", "BREW10", "TEA4TWO", "GIFT20", "STUDENT15"} {
		c := models.Coupon{
			Code: code, Kind: []string{"percent", "percent", "fixed"}[i%3], Amount: float64([]int{5, 10, 15, 20, 25, 30}[r.IntN(6)]),
			MaxUses: int64([]int{0, 100, 250, 500}[r.IntN(4)]), Active: i%5 != 4, CreatedAt: ago(float64(30 + r.IntN(300))),
		}
		c.Uses = int64(r.IntN(240))
		if c.MaxUses > 0 {
			c.Uses = min(c.Uses, c.MaxUses)
		}
		if i%3 != 0 {
			expires := ago(float64(60 - r.IntN(150))).Truncate(24 * time.Hour)
			c.ExpiresAt = &expires
			c.Active = c.Active && expires.After(now)
		}
		c.UpdatedAt = c.CreatedAt
		coupons = append(coupons, c)
	}
	if err := model.CreateMany(ctx, coupons); err != nil {
		return err
	}

	var posts []models.Post
	for i, title := range postTitles {
		p := models.Post{
			UserID: members[(i%(len(members)-1))+1].ID, Title: title, Status: "published", Featured: i%7 == 2,
			Excerpt: "Notes from our roastery: " + strings.ToLower(title[:1]) + title[1:] + ".",
			Body:    "We wrote this for everyone who wants a better cup at home.\n\nStart with fresh beans, clean water and a little patience.",
		}
		published := ago(float64(len(postTitles)-i) * 14)
		switch {
		case i == len(postTitles)-1:
			p.Status, p.PublishedAt = "draft", nil
		case i == len(postTitles)-2:
			p.Status = "scheduled"
			soon := now.AddDate(0, 0, 5).Truncate(time.Hour)
			p.PublishedAt = &soon
		default:
			p.PublishedAt = &published
		}
		p.CreatedAt = published.AddDate(0, 0, -3)
		p.UpdatedAt = published
		posts = append(posts, p)
	}
	if err := model.CreateMany(ctx, posts); err != nil {
		return err
	}
	if has, err := schema.HasTable(ctx, "order_items"); err != nil {
		return err
	} else if has {
		if err := fillOrderItems(ctx); err != nil {
			return err
		}
	}
	return nil
}

func upgradeShopTables(ctx context.Context) error {
	if has, err := schema.HasColumn(ctx, "categories", "position"); err != nil {
		return err
	} else if !has {
		if err := schema.Alter(ctx, "categories", func(t *schema.Blueprint) {
			t.BigInteger("position").Default(0)
		}); err != nil {
			return err
		}
		cats, err := model.Query[models.Category]().OrderBy("id").Get(ctx)
		if err != nil {
			return err
		}
		for i := range cats {
			if _, err := db.Table("categories").WhereEq("id", cats[i].ID).Update(ctx, db.Values{"position": int64(i + 1)}); err != nil {
				return err
			}
		}
	}
	if has, err := schema.HasColumn(ctx, "orders", "express"); err != nil {
		return err
	} else if !has {
		if err := schema.Alter(ctx, "orders", func(t *schema.Blueprint) {
			t.Boolean("express").Default(false)
		}); err != nil {
			return err
		}
		orders, err := model.Query[models.Order]().Select("id").OrderBy("id").Get[models.Order](ctx)
		if err != nil {
			return err
		}
		for i := range orders {
			if orders[i].ID%4 == 0 {
				if _, err := db.Table("orders").WhereEq("id", orders[i].ID).Update(ctx, db.Values{"express": true}); err != nil {
					return err
				}
			}
		}
	}
	if has, err := schema.HasColumn(ctx, "orders", "gift_wrap"); err != nil {
		return err
	} else if !has {
		if err := schema.Alter(ctx, "orders", func(t *schema.Blueprint) {
			t.Boolean("gift_wrap").Default(false)
		}); err != nil {
			return err
		}
		orders, err := model.Query[models.Order]().Select("id").OrderBy("id").Get[models.Order](ctx)
		if err != nil {
			return err
		}
		for i := range orders {
			if orders[i].ID%6 == 0 {
				if _, err := db.Table("orders").WhereEq("id", orders[i].ID).Update(ctx, db.Values{"gift_wrap": true}); err != nil {
					return err
				}
			}
		}
	}
	if has, err := schema.HasTable(ctx, "order_items"); err != nil {
		return err
	} else if !has {
		if err := schema.Create(ctx, "order_items", func(t *schema.Blueprint) {
			t.ID()
			t.ForeignID("order_id").Index()
			t.ForeignID("product_id").Index()
			t.String("sku")
			t.String("name")
			t.BigInteger("quantity").Default(1)
			t.Double("price").Default(0)
			t.BigInteger("position").Default(0)
		}); err != nil {
			return err
		}
		return fillOrderItems(ctx)
	}
	return nil
}

func fillOrderItems(ctx context.Context) error {
	count, err := model.Query[models.OrderItem]().Count(ctx)
	if err != nil || count > 0 {
		return err
	}
	orders, err := model.Query[models.Order]().Select("id").OrderBy("id").Get[models.Order](ctx)
	if err != nil || len(orders) == 0 {
		return err
	}
	products, err := model.Query[models.Product]().OrderBy("id").Get(ctx)
	if err != nil || len(products) == 0 {
		return err
	}
	r := rand.New(rand.NewPCG(2026, 1205))
	items := make([]models.OrderItem, 0, len(orders)*2)
	for _, o := range orders {
		n := 1 + r.IntN(3)
		for pos := 1; pos <= n; pos++ {
			p := products[r.IntN(len(products))]
			items = append(items, models.OrderItem{
				OrderID:   o.ID,
				ProductID: p.ID,
				SKU:       p.SKU,
				Name:      p.Name,
				Quantity:  int64(1 + r.IntN(2)),
				Price:     p.Price,
				Position:  int64(pos),
			})
		}
	}
	return model.CreateMany(ctx, items)
}
