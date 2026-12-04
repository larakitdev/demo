package admin

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"time"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/model"
)

// Orders that brought money in.
var earning = []string{"paid", "shipped", "delivered"}

// earned is one order as the revenue chart reads it.
type earned struct {
	PlacedAt time.Time
	Total    float64
}

var regions = []struct {
	name      string
	countries []string
}{
	{"European Union", []string{"Germany", "France", "Netherlands", "Spain"}},
	{"Turkey", []string{"Turkey"}},
	{"United Kingdom", []string{"United Kingdom"}},
	{"United States", []string{"United States"}},
}

type sold struct {
	PlacedAt time.Time
	Total    float64
	Status   string
}

// rising colors a change: green when it went up, red when it went down.
func rising(now, then float64) string {
	switch {
	case then == 0 || now == then:
		return ""
	case now > then:
		return "success"
	}
	return "danger"
}

func dashboard() []*larakit.Widget {
	inRange := func(ctx context.Context) *model.Builder[models.Order] {
		d := larakit.Dates(ctx)
		return model.Query[models.Order]().Where("placed_at", ">=", d.From).Where("placed_at", "<", d.Until)
	}
	// before is the same number of days just before the chosen ones, to compare with.
	before := func(ctx context.Context) *model.Builder[models.Order] {
		d := larakit.Dates(ctx)
		return model.Query[models.Order]().Where("placed_at", ">=", d.From.Add(-d.Until.Sub(d.From))).Where("placed_at", "<", d.From)
	}
	return []*larakit.Widget{
		larakit.Stats("overview", "Overview", func(ctx context.Context) ([]larakit.Stat, error) {
			// The database adds up; only the totals come here.
			revenue, err := inRange(ctx).WhereIn("status", earning).Sum[float64](ctx, "total")
			if err != nil {
				return nil, err
			}
			orders, err := inRange(ctx).Count(ctx)
			if err != nil {
				return nil, err
			}
			earlier, err := before(ctx).WhereIn("status", earning).Sum[float64](ctx, "total")
			if err != nil {
				return nil, err
			}
			earlierOrders, err := before(ctx).Count(ctx)
			if err != nil {
				return nil, err
			}
			paid, err := inRange(ctx).WhereIn("status", earning).Count(ctx)
			if err != nil {
				return nil, err
			}
			d := larakit.Dates(ctx)
			days := d.Days()
			// Each day's revenue and orders, for the small lines under the numbers.
			placed, err := inRange(ctx).Select("placed_at", "total", "status").Get[sold](ctx)
			if err != nil {
				return nil, err
			}
			perDay, countPerDay := make([]float64, len(days)), make([]float64, len(days))
			for _, o := range placed {
				if i := int(o.PlacedAt.Sub(d.From) / (24 * time.Hour)); i >= 0 && i < len(days) {
					countPerDay[i]++
					if slices.Contains(earning, o.Status) {
						perDay[i] += o.Total
					}
				}
			}
			customers, err := model.Query[models.Customer]().Where("created_at", ">=", d.From).Where("created_at", "<", d.Until).Count(ctx)
			if err != nil {
				return nil, err
			}
			return []larakit.Stat{
				{Label: "Revenue", Icon: "chart", Value: dollars(revenue), Note: trend(revenue, earlier, len(days)), Color: rising(revenue, earlier), Chart: perDay},
				{Label: "Orders", Icon: "cart", Value: orders, Screen: "orders", Note: trend(float64(orders), float64(earlierOrders), len(days)), Color: rising(float64(orders), float64(earlierOrders)), Chart: countPerDay},
				{Label: "Average order", Icon: "tag", Value: dollars(revenue / float64(max(paid, 1))), Note: fmt.Sprintf("from %d paid orders", paid)},
				{Label: "New customers", Icon: "users", Value: customers, Screen: "customers"},
			}, nil
		}).Wide(),
		larakit.LineChart("revenue", "Revenue per day", func(ctx context.Context) ([]larakit.Point, error) {
			d := larakit.Dates(ctx)
			days := d.Days()
			values := make([]float64, len(days))
			// Only the two columns the chart needs, and only in the chosen dates.
			orders, err := inRange(ctx).WhereIn("status", earning).Select("placed_at", "total").Get[earned](ctx)
			for _, o := range orders {
				if i := int(o.PlacedAt.Sub(d.From) / (24 * time.Hour)); i >= 0 && i < len(values) {
					values[i] += o.Total
				}
			}
			points := make([]larakit.Point, len(days))
			for i, day := range days {
				points[i] = larakit.Point{Label: day.Format("Jan 2"), Value: float64(int(values[i]*100)) / 100}
			}
			return points, err
		}),
		larakit.BarChart("by-status", "Orders by status", func(ctx context.Context) ([]larakit.Point, error) {
			var points []larakit.Point
			for _, s := range statuses {
				n, err := inRange(ctx).WhereEq("status", s.Value).Count(ctx)
				if err != nil {
					return nil, err
				}
				// Each bar opens the orders of its status, placed in the same dates.
				d := larakit.Dates(ctx)
				q := url.Values{"filter.status": {fmt.Sprint(s.Value)}, "filter.placed_at": {d.From.Format(time.DateOnly), d.Until.AddDate(0, 0, -1).Format(time.DateOnly)}}
				points = append(points, larakit.Point{Label: s.Label, Value: float64(n), Href: "orders?" + q.Encode()})
			}
			return points, nil
		}).Link("All orders", "orders"),
		larakit.ColumnChart("by-weekday", "Orders by weekday", func(ctx context.Context) ([]larakit.Point, error) {
			orders, err := inRange(ctx).Select("placed_at", "total").Get[earned](ctx)
			counts := make([]float64, 7)
			for _, o := range orders {
				counts[(int(o.PlacedAt.Weekday())+6)%7]++ // Monday first
			}
			points := make([]larakit.Point, 7)
			for i, day := range []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"} {
				points[i] = larakit.Point{Label: day, Value: counts[i]}
			}
			return points, err
		}),
		larakit.DoughnutChart("by-region", "Customers by region", func(ctx context.Context) ([]larakit.Point, error) {
			var points []larakit.Point
			for _, r := range regions {
				n, err := model.Query[models.Customer]().WhereIn("country", r.countries).Count(ctx)
				if err != nil {
					return nil, err
				}
				// Each slice opens the customers of its countries.
				q := url.Values{"filter.country": r.countries}
				points = append(points, larakit.Point{Label: r.name, Value: float64(n), Href: "customers?" + q.Encode()})
			}
			return points, nil
		}).Link("All customers", "customers"),
		larakit.ColumnChart("by-month", "Revenue in the last 12 months", func(ctx context.Context) ([]larakit.Point, error) {
			now := time.Now().UTC()
			first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -11, 0)
			orders, err := model.Query[models.Order]().Where("placed_at", ">=", first).WhereIn("status", earning).Select("placed_at", "total").Get[earned](ctx)
			values := make([]float64, 12)
			for _, o := range orders {
				if i := (o.PlacedAt.Year()-first.Year())*12 + int(o.PlacedAt.Month()-first.Month()); i >= 0 && i < 12 {
					values[i] += o.Total
				}
			}
			points := make([]larakit.Point, 12)
			for i := range points {
				points[i] = larakit.Point{Label: first.AddDate(0, i, 0).Format("Jan"), Value: float64(int(values[i]))}
			}
			return points, err
		}).Wide(),
		larakit.List("reviews", "Latest reviews", 5, func(_ context.Context, q *model.Builder[models.Review]) *model.Builder[models.Review] {
			return q.OrderByDesc("created_at")
		},
			larakit.Text("title", "Review").Description("product.name"),
			larakit.Badge("rating", "Rating").Labels(stars).Colors(map[string]string{"1": "danger", "2": "danger", "3": "warning", "4": "success", "5": "success"}),
			larakit.Badge("status", "Status").Colors(reviewColors).Labels(choiceLabels(reviewStatuses)),
		).Screen("reviews").Link("View all", "reviews"),
		larakit.List("latest", "Latest orders", 6, func(_ context.Context, q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.OrderByDesc("placed_at")
		},
			larakit.Text("number", "Order"), larakit.Text("customer.name", "Customer"),
			larakit.Badge("status", "Status").Colors(statusColors).Labels(statusLabels()), larakit.Text("total", "Total").Money("USD").End(),
		).Screen("orders").Link("View all", "orders?sort=-placed_at"),
		larakit.List("low-stock", "Running low", 6, func(_ context.Context, q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.Where("stock", "<", 10).WhereEq("active", true).OrderBy("stock")
		}, larakit.Text("name", "Product"), larakit.Text("stock", "In stock").End()).Screen("products").Link("View all", "products?filter.low=on"),
	}
}

// trend compares a number with the one of the days before, such as "↑ 12% vs. previous 30 days".
func trend(now, then float64, days int) string {
	if then == 0 {
		return ""
	}
	change := (now - then) / then * 100
	arrow := "↑"
	if change < 0 {
		arrow, change = "↓", -change
	}
	return fmt.Sprintf("%s %.0f%% vs. previous %d days", arrow, change, days)
}

func dollars(v float64) string {
	whole, cents := int64(v), int64(v*100)%100
	s := fmt.Sprint(whole)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return fmt.Sprintf("$%s.%02d", s, cents)
}
