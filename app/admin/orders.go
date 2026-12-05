package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
	"github.com/larakitdev/larakit-go/action"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"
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
		Query(func(_ context.Context, q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.With("items")
		}).
		Tabs(
			larakit.NewTab[models.Order]("all", "All").Icon("list").Color("primary").Default(),
			larakit.NewTab[models.Order]("pending", "Pending").Icon("clock").Color("warning").
				Query(func(_ context.Context, q *model.Builder[models.Order]) *model.Builder[models.Order] {
					return q.WhereEq("status", "pending")
				}),
			larakit.NewTab[models.Order]("paid", "Paid").Icon("credit-card").Color("info").
				Query(func(_ context.Context, q *model.Builder[models.Order]) *model.Builder[models.Order] {
					return q.WhereEq("status", "paid")
				}),
			larakit.NewTab[models.Order]("shipped", "Shipped").Icon("truck").Color("indigo").
				Query(func(_ context.Context, q *model.Builder[models.Order]) *model.Builder[models.Order] {
					return q.WhereEq("status", "shipped")
				}),
			larakit.NewTab[models.Order]("delivered", "Delivered").Icon("check").Color("success").
				Query(func(_ context.Context, q *model.Builder[models.Order]) *model.Builder[models.Order] {
					return q.WhereEq("status", "delivered")
				}),
			larakit.NewTab[models.Order]("cancelled", "Cancelled").Icon("x").Color("gray").
				Query(func(_ context.Context, q *model.Builder[models.Order]) *model.Builder[models.Order] {
					return q.WhereEq("status", "cancelled")
				}),
		).
		Columns(
			larakit.Text("number", "Order #").Sortable().Searchable().Copyable().NoWrap().
				Summarize(larakit.Count().Label("Orders")),
			larakit.Text("customer.name", "Customer").Searchable().Description("customer.email"),
			// resources/js/larakit/components/OrderStatus.tsx puts an icon before Larakit's badge.
			larakit.Badge("status", "Status").Sortable().Colors(statusColors).
				Component("OrderStatus").
				Props(map[string]any{"icons": map[string]string{"pending": "⏳", "paid": "💳", "shipped": "🚚", "delivered": "✅", "cancelled": "✖️"}}),
			larakit.Bool("express", "Express").Center().Toggleable(),
			larakit.Text("total", "Total").Money("USD").Sortable().End().
				Summarize(
					larakit.Sum().Label("Total").Money("USD"),
					larakit.Avg().Label("Average").Money("USD"),
				),
			larakit.Text("placed_at", "Placed").DateTime().Sortable().NoWrap(),
			larakit.Text("tracking", "Tracking").Placeholder("—").Hidden(),
		).
		DefaultSort("-placed_at").
		Groups(
			larakit.GroupBy{Key: "status", Label: "Status", Collapsible: true},
			larakit.GroupBy{Key: "customer.country", Label: "Country", Collapsible: true},
		).
		DefaultGroup("status", "desc").
		Exportable().
		Infolist(
			larakit.Callout("Order Overview").
				Description("Read-only order summary with customer details, fulfillment tier, and line items.").
				Icon("cart").
				Color("info"),
			larakit.Section("Summary",
				larakit.TextEntry("number", "Order #").Copyable().Icon("tag"),
				larakit.BadgeEntry("status", "Status").Colors(statusColors).Labels(statusLabels()),
				larakit.TextEntry("total", "Total").Money("USD").Icon("credit-card").IconColor("success"),
				larakit.TextEntry("placed_at", "Placed").DateTime().Icon("calendar"),
				larakit.BoolEntry("gift_wrap", "Gift wrap").TrueIcon("check").FalseIcon("x"),
				larakit.IconEntry("express", "Shipping speed").TrueIcon("truck").FalseIcon("package").
					Colors(map[string]string{"true": "info", "false": "gray"}).
					Labels(map[string]string{"true": "Express courier", "false": "Standard shipping"}),
			).Icon("cart").Columns(2),
			larakit.Section("Customer & Fulfillment",
				larakit.TextEntry("customer.name", "Customer").Icon("user").IconColor("primary"),
				larakit.TextEntry("customer.email", "Email").Copyable().Icon("mail"),
				larakit.TextEntry("customer.country", "Country").Icon("globe"),
				larakit.TextEntry("tracking", "Tracking number").Copyable().Placeholder("Not shipped yet").Icon("truck"),
				larakit.TextEntry("note", "Warehouse note").Placeholder("No special instructions").SpanFull(),
			).Icon("truck").Columns(2),
			larakit.Section("Line Items",
				larakit.RepeatableEntry("items", "Purchased items",
					larakit.TextEntry("sku", "SKU").Copyable(),
					larakit.TextEntry("name", "Product"),
					larakit.TextEntry("quantity", "Qty").Number(0),
					larakit.TextEntry("price", "Unit price").Money("USD"),
				).Columns(4).SpanFull(),
			).Icon("package"),
		).
		InfolistColumns(2).
		Relations(
			larakit.HasMany[models.Order, models.OrderItem]("items", "Order Items", "order_id", orderItemsResource()).Icon("package"),
		).
		AllowCreate(room[models.Order]).
		Form(fillOrder,
			larakit.Section("Order",
				larakit.TextInput("number", "Number").Disabled().HiddenOn(larakit.Create),
				larakit.SelectFrom[models.Customer]("customer_id", "Customer", "name", nil).Required().
					Creating(addCustomer, larakit.TextInput("name", "Name").Required(), larakit.TextInput("email", "Email").Email().Required()),
				larakit.Select("status", "Status").Choices(statuses...).Default("pending").Required(),
				// resources/js/larakit/components/MoneyInput.tsx: typed as people write dollars.
				larakit.TextInput("total", "Total").Numeric().Min(0).Step(0.01).Prefix("$").Default(0).
					Component("MoneyInput").Props(map[string]any{"currency": "USD", "locale": "en-US"}),
			).Columns(2).
				// resources/js/larakit/components/OrderSection.tsx draws the heading, with this picture.
				Props(map[string]any{"image": "/images/order.svg"}).
				Component("OrderSection"),
			larakit.Section("Shipping",
				larakit.Toggle("express", "Express shipping").OnColor("info"),
				larakit.Toggle("gift_wrap", "Gift wrap").OnColor("primary"),
				larakit.TextInput("tracking", "Tracking number").Placeholder("1Z 999 AA1 0123 4567").
					VisibleWhen("status", "shipped", "delivered").RequiredWhen("status", "shipped"),
				larakit.Textarea("note", "Note for the warehouse").Rows(3).SpanFull(),
			).Columns(2).Collapsible(),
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
				Icon("truck").Color("success").Authorize(func(_ context.Context, o *models.Order) bool { return o.Status == "paid" }).
				// resources/js/larakit/components/ShipButton.tsx draws the button.
				Component("ShipButton").Props(map[string]any{"icon": "🚚"}),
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

func orderItemsResource() *larakit.Resource[models.OrderItem] {
	return larakit.For[models.OrderItem]("order-items", "Order Items").Icon("package").
		Columns(
			larakit.Text("position", "#").Number(0).Sortable().End(),
			larakit.Text("sku", "SKU").Sortable().Searchable().Copyable().NoWrap(),
			larakit.Text("name", "Product").Sortable().Searchable().EditableText(),
			larakit.Text("quantity", "Qty").Number(0).Sortable().End().EditableNumber().
				Summarize(larakit.Sum().Label("Units")),
			larakit.Text("price", "Unit price").Money("USD").Sortable().End(),
		).
		DefaultSort("position").
		Reorderable("position").
		Exportable().
		AllowCreate(room[models.OrderItem]).
		UpdateCell("quantity", func(_ context.Context, item *models.OrderItem, val any) error {
			q := int64(val.(float64))
			if q < 1 || q > 1000 {
				return &web.InputError{Fields: validation.Errors{{Field: "value", Messages: []string{"Quantity must be between 1 and 1000."}}}}
			}
			item.Quantity = q
			return nil
		}).
		Form(fillOrderItem,
			larakit.SelectFrom[models.Product]("product_id", "Product", "name", nil).Required(),
			larakit.TextInput("name", "Item label").Required(),
			larakit.TextInput("sku", "SKU").Required(),
			larakit.TextInput("quantity", "Quantity").Integer().Min(1).Max(1000).Default(1).Required(),
			larakit.TextInput("price", "Unit price").Numeric().Min(0).Step(0.01).Prefix("$").Required(),
		).
		Deletable()
}

// fillOrder gives a new order the next number.
func fillOrder(in models.OrderInput, o *models.Order) {
	o.CustomerID, o.Status, o.Total, o.Express, o.GiftWrap, o.Tracking, o.Note =
		in.CustomerID, in.Status, in.Total, in.Express, in.GiftWrap, in.Tracking, in.Note
	if o.ID == 0 {
		o.PlacedAt = time.Now().UTC()
		o.Number = fmt.Sprintf("ORD-%d", o.PlacedAt.UnixMilli()%1000000+100000)
	}
}

func fillOrderItem(in models.OrderItemInput, item *models.OrderItem) {
	if in.OrderID != nil {
		item.OrderID = *in.OrderID
	}
	item.ProductID, item.SKU, item.Name, item.Quantity, item.Price =
		in.ProductID, in.SKU, in.Name, in.Quantity, in.Price
	if item.ID == 0 && item.Position == 0 {
		item.Position = 99
	}
}

func pendingOrders(ctx context.Context) (int, error) {
	return model.Query[models.Order]().WhereEq("status", "pending").Count(ctx)
}
