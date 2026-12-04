package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
	"github.com/larakitdev/larakit-go/action"
	"go.laravel.com/model"
)

// The steps of an order, in order.
var statuses = []larakit.Choice{
	{Value: "pending", Label: "Pending", Description: "Waiting for payment"},
	{Value: "paid", Label: "Paid", Description: "Ready to pack and ship"},
	{Value: "shipped", Label: "Shipped", Description: "On its way"},
	{Value: "delivered", Label: "Delivered"},
	{Value: "cancelled", Label: "Cancelled"},
}

var statusColors = map[string]string{"pending": "warning", "paid": "info", "shipped": "primary", "delivered": "success", "cancelled": "gray"}

func statusLabels() map[string]string {
	return choiceLabels(statuses)
}

func Orders() *larakit.Resource[models.Order] {
	return larakit.For[models.Order]("orders", "Orders").Icon("cart").Group("Shop").GloballySearchable().
		NavigationBadge(pendingOrders).
		Columns(
			larakit.Text("number", "Order").Sortable().Searchable().Copyable().NoWrap(),
			larakit.Text("customer.name", "Customer").Searchable().Description("customer.email"),
			larakit.Badge("status", "Status").Sortable().Colors(statusColors),
			larakit.Text("total", "Total").Money("USD").Sortable().End(),
			larakit.Text("placed_at", "Placed").DateTime().Sortable().NoWrap(),
			larakit.Text("tracking", "Tracking").Placeholder("—").Hidden(),
		).
		DefaultSort("-placed_at").
		Viewable().
		AllowCreate(room[models.Order]).
		Form(fillOrder,
			larakit.Section("Order",
				larakit.TextInput("number", "Number").Disabled().HiddenOn(larakit.Create),
				larakit.SelectFrom[models.Customer]("customer_id", "Customer", "name", nil).Required().
					Creating(addCustomer, larakit.TextInput("name", "Name").Required(), larakit.TextInput("email", "Email").Email().Required()),
				larakit.Select("status", "Status").Choices(statuses...).Default("pending").Required(),
				larakit.TextInput("total", "Total").Numeric().Min(0).Step(0.01).Prefix("$").Default(0),
			).Columns(2),
			larakit.Section("Shipping",
				larakit.TextInput("tracking", "Tracking number").Placeholder("1Z 999 AA1 0123 4567").
					VisibleWhen("status", "shipped", "delivered").RequiredWhen("status", "shipped"),
				larakit.Textarea("note", "Note for the warehouse").Rows(3),
			).Collapsible(),
		).
		Filters(
			larakit.SelectFilter[models.Order]("status", "Status", statuses...).Multiple(),
			larakit.SelectFilterFrom[models.Order, models.Customer]("customer", "Customer", "name", nil).Column("customer_id"),
			larakit.DateFilter[models.Order]("placed_at", "Placed"),
		).
		// A click on the row shows the order, so the row keeps the buttons small: an eye, and Edit in the menu.
		ViewButton(larakit.Button{IconOnly: true}).EditButton(larakit.Button{InMenu: true}).
		Actions(
			larakit.Ask("ship", "Mark as shipped", func(ctx context.Context, o *models.Order, in models.ShipInput) (string, error) {
				o.Status, o.Tracking = "shipped", in.Tracking
				return "Order " + o.Number + " is on its way.", model.Save(ctx, o)
			}, larakit.TextInput("tracking", "Tracking number").Required().Autofocus()).
				Icon("truck").Color("success").Authorize(func(_ context.Context, o *models.Order) bool { return o.Status == "paid" }),
			action.New("cancel", "Cancel", func(ctx context.Context, o *models.Order) (string, error) {
				o.Status = "cancelled"
				return "Order " + o.Number + " was cancelled.", model.Save(ctx, o)
			}).Icon("x").Danger().Confirm("Cancel this order? The customer is not charged.").
				Authorize(func(_ context.Context, o *models.Order) bool { return o.Status == "pending" || o.Status == "paid" }),
		).
		BulkActions(
			action.NewBulk("paid", "Mark as paid", func(ctx context.Context, orders []*models.Order) (string, error) {
				for _, o := range orders {
					o.Status = "paid"
					if err := model.Save(ctx, o); err != nil {
						return "", err
					}
				}
				return fmt.Sprintf("%d marked as paid.", len(orders)), nil
			}).Icon("credit-card").Authorize(func(_ context.Context, o *models.Order) bool { return o.Status == "pending" }),
		).
		Empty("No orders found", "Try another search or fewer filters.")
}

// fillOrder gives a new order the next number.
func fillOrder(in models.OrderInput, o *models.Order) {
	o.CustomerID, o.Status, o.Total, o.Tracking, o.Note = in.CustomerID, in.Status, in.Total, in.Tracking, in.Note
	if o.ID == 0 {
		o.PlacedAt = time.Now().UTC()
		o.Number = fmt.Sprintf("ORD-%d", o.PlacedAt.UnixMilli()%1000000+100000)
	}
}

func pendingOrders(ctx context.Context) (int, error) {
	return model.Query[models.Order]().WhereEq("status", "pending").Count(ctx)
}
