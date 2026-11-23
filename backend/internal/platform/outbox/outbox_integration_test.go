//go:build integration

package outbox

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db/dbtest"
)

func migratedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := dbtest.EmptyDatabase(t)
	if err := db.Migrate(url); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	pool, err := db.Connect(context.Background(), url)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func newEvent(t *testing.T, name string) contracts.Event {
	t.Helper()
	e, err := contracts.NewEvent(name, uuid.New(), uuid.New(), "req-1", map[string]int{"n": 1})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func enqueueCommitted(t *testing.T, pool *pgxpool.Pool, events ...contracts.Event) {
	t.Helper()
	err := pgx.BeginFunc(context.Background(), pool, func(tx pgx.Tx) error {
		for _, e := range events {
			if err := Enqueue(context.Background(), tx, e); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}
}

func count(t *testing.T, pool *pgxpool.Pool, sql string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), sql).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestEventIsNotPersistedWhenDomainTransactionRollsBack(t *testing.T) {
	ctx := context.Background()
	pool := migratedPool(t)
	errDomain := errors.New("domain rule failed")

	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO organizations (legal_name) VALUES ('Rolled back')`); err != nil {
			return err
		}
		if err := Enqueue(ctx, tx, newEvent(t, "organization_created")); err != nil {
			return err
		}
		return errDomain
	})
	if !errors.Is(err, errDomain) {
		t.Fatalf("want the domain error, got %v", err)
	}
	if n := count(t, pool, `SELECT count(*) FROM outbox_events`); n != 0 {
		t.Fatalf("outbox has %d events after rollback, want 0", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM organizations`); n != 0 {
		t.Fatalf("domain change persisted after rollback")
	}

	enqueueCommitted(t, pool, newEvent(t, "organization_created"))
	if n := count(t, pool, `SELECT count(*) FROM outbox_events WHERE published_at IS NULL`); n != 1 {
		t.Fatalf("committed event missing: %d pending", n)
	}
}

func TestDispatchPublishesPendingEventsOnceInOrder(t *testing.T) {
	ctx := context.Background()
	pool := migratedPool(t)
	first, second := newEvent(t, "first"), newEvent(t, "second")
	enqueueCommitted(t, pool, first, second)

	var got []contracts.Event
	record := func(_ context.Context, e contracts.Event) error { got = append(got, e); return nil }
	n, err := DispatchPending(ctx, pool, record, 10)
	if err != nil || n != 2 {
		t.Fatalf("DispatchPending = %d, %v; want 2, nil", n, err)
	}
	if got[0].ID != first.ID || got[1].ID != second.ID || string(got[0].Payload) != string(first.Payload) ||
		got[0].OrganizationID != first.OrganizationID || got[0].CorrelationID != "req-1" ||
		!got[0].OccurredAt.Equal(first.OccurredAt) || got[0].OccurredAt.Location() != time.UTC {
		t.Fatalf("published events differ from the enqueued ones: %+v", got)
	}

	if n, err := DispatchPending(ctx, pool, record, 10); err != nil || n != 0 || len(got) != 2 {
		t.Fatalf("second dispatch republished events: n=%d err=%v total=%d", n, err, len(got))
	}
}

func TestDispatchKeepsEventPendingWhenPublishFails(t *testing.T) {
	ctx := context.Background()
	pool := migratedPool(t)
	first, second := newEvent(t, "first"), newEvent(t, "second")
	enqueueCommitted(t, pool, first, second)

	errBroker := errors.New("broker down")
	failSecond := func(_ context.Context, e contracts.Event) error {
		if e.ID == second.ID {
			return errBroker
		}
		return nil
	}
	n, err := DispatchPending(ctx, pool, failSecond, 10)
	if !errors.Is(err, errBroker) || n != 1 {
		t.Fatalf("DispatchPending = %d, %v; want 1 and the publish error", n, err)
	}

	var retried []uuid.UUID
	ok := func(_ context.Context, e contracts.Event) error { retried = append(retried, e.ID); return nil }
	if n, err := DispatchPending(ctx, pool, ok, 10); err != nil || n != 1 || retried[0] != second.ID {
		t.Fatalf("retry = %d, %v, %v; want only the failed event", n, err, retried)
	}
}
