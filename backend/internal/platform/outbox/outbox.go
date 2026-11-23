// Package outbox stores domain events atomically with the change that caused
// them and hands them to a publisher afterwards.
package outbox

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
)

// Enqueue requires the domain transaction, so the event exists only if the change commits.
func Enqueue(ctx context.Context, tx pgx.Tx, e contracts.Event) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO outbox_events (id, name, organization_id, aggregate_id, occurred_at, payload, correlation_id)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''))`,
		e.ID, e.Name, e.OrganizationID, e.AggregateID, e.OccurredAt, string(e.Payload), e.CorrelationID)
	return err
}

type Publisher func(ctx context.Context, e contracts.Event) error

// DispatchPending publishes up to limit pending events in order and marks them
// published. It stops at the first publish error, keeping that event and the
// following ones pending; delivery is at least once, so consumers must be idempotent.
// shortcut: no backoff or dead-letter; add both when a real queue replaces the log publisher.
func DispatchPending(ctx context.Context, pool *pgxpool.Pool, publish Publisher, limit int) (int, error) {
	var published int
	var publishErr error
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, name, organization_id, aggregate_id, occurred_at, payload, COALESCE(correlation_id, '')
			FROM outbox_events WHERE published_at IS NULL
			ORDER BY occurred_at, id LIMIT $1 FOR UPDATE SKIP LOCKED`, limit)
		if err != nil {
			return err
		}
		events, err := pgx.CollectRows(rows, pgx.RowToStructByPos[contracts.Event])
		if err != nil {
			return err
		}
		for _, e := range events {
			e.OccurredAt = e.OccurredAt.UTC()
			if publishErr = publish(ctx, e); publishErr != nil {
				break
			}
			if _, err := tx.Exec(ctx, `UPDATE outbox_events SET published_at = now() WHERE id = $1`, e.ID); err != nil {
				return err
			}
			published++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return published, publishErr
}
