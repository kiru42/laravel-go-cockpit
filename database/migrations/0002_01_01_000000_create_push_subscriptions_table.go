package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPushSubscriptionsTable(ctx context.Context) error {
	return schema.Create(ctx, "push_subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.Text("endpoint")
		table.String("endpoint_hash").Unique()
		table.String("p256dh")
		table.String("auth")
		table.Timestamps()
	})
}
