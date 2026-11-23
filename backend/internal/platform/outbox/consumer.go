package outbox

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// FirstDelivery records, inside the consumer's own transaction, that consumer
// applied eventID. false means a redelivery whose effects already committed.
func FirstDelivery(ctx context.Context, tx pgx.Tx, consumer string, eventID uuid.UUID) (bool, error) {
	tag, err := tx.Exec(ctx, `INSERT INTO processed_events (consumer, event_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		consumer, eventID)
	return tag.RowsAffected() == 1, err
}
