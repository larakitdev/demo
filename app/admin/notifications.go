package admin

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/larakitdev/demo/app/models"
	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/model"
)

var notificationIDs = []string{"paid-orders", "low-stock", "pending-reviews", "draft-posts"}

func notifications() *larakit.Notifications {
	var mu sync.Mutex
	read := map[string]bool{}
	at := time.Now().UTC()

	return &larakit.Notifications{
		Poll: 30 * time.Second,
		List: func(ctx context.Context) ([]larakit.Notification, error) {
			paidOrders, err := model.Query[models.Order]().WhereEq("status", "paid").Count(ctx)
			if err != nil {
				return nil, err
			}
			lowStock, err := model.Query[models.Product]().WhereEq("active", true).Where("stock", "<", 10).Count(ctx)
			if err != nil {
				return nil, err
			}
			pendingReviews, err := model.Query[models.Review]().WhereEq("status", "pending").Count(ctx)
			if err != nil {
				return nil, err
			}
			draftPosts, err := model.Query[models.Post]().WhereEq("status", "draft").Count(ctx)
			if err != nil {
				return nil, err
			}

			mu.Lock()
			defer mu.Unlock()

			var list []larakit.Notification
			add := func(id, title, body, icon, color, href string, count int) {
				if count <= 0 {
					return
				}
				list = append(list, larakit.Notification{
					ID:    id,
					Title: title,
					Body:  body,
					Icon:  icon,
					Color: color,
					Href:  href,
					At:    at,
					Read:  read[id],
				})
			}

			add("paid-orders",
				fmt.Sprintf("%d orders ready to ship", paidOrders),
				"Paid orders are waiting for a tracking number.",
				"truck", "info", "/admin/orders?filter.status=paid", paidOrders)
			add("low-stock",
				fmt.Sprintf("%d products running low", lowStock),
				"Active items have fewer than 10 pcs in stock.",
				"warning", "warning", "/admin/products?filter.low=on", lowStock)
			add("pending-reviews",
				fmt.Sprintf("%d reviews waiting", pendingReviews),
				"Customer reviews are waiting for moderation.",
				"message", "primary", "/admin/reviews?filter.status=pending", pendingReviews)
			add("draft-posts",
				fmt.Sprintf("%d draft blog posts", draftPosts),
				"Unpublished drafts are ready for review.",
				"file", "gray", "/admin/posts?filter.status=draft", draftPosts)

			return list, nil
		},
		Read: func(_ context.Context, ids []string, all bool) error {
			mu.Lock()
			defer mu.Unlock()
			if all {
				for _, id := range notificationIDs {
					read[id] = true
				}
				return nil
			}
			for _, id := range ids {
				read[id] = true
			}
			return nil
		},
	}
}
