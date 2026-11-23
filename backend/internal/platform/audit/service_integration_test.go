//go:build integration

package audit

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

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

func TestRecordPersistsEvent(t *testing.T) {
	ctx := context.Background()
	pool := migratedPool(t)
	resourceID := uuid.New()

	err := NewService(pool).Record(ctx, Event{
		Action: "organization.updated", ResourceType: "organization", ResourceID: resourceID.String(),
		RequestID: "req-1", Origin: "203.0.113.7",
		Before: json.RawMessage(`{"legal_name":"Antes"}`), After: json.RawMessage(`{"legal_name":"Después"}`),
	})
	if err != nil {
		t.Fatalf("Record: %v", err)
	}

	var action, after string
	var actorIsNull bool
	if err := pool.QueryRow(ctx, `SELECT action, after->>'legal_name', actor_user_id IS NULL
		FROM audit_events WHERE resource_id = $1 AND occurred_at IS NOT NULL`, resourceID.String()).Scan(&action, &after, &actorIsNull); err != nil {
		t.Fatalf("read event: %v", err)
	}
	if action != "organization.updated" || after != "Después" || !actorIsNull {
		t.Fatalf("got action=%q after=%q actorNull=%v", action, after, actorIsNull)
	}
}

func TestAuditEventCannotBeUpdatedOrDeleted(t *testing.T) {
	ctx := context.Background()
	pool := migratedPool(t)
	if err := NewService(pool).Record(ctx, Event{Action: "session.signed_in", ResourceType: "session", Origin: "worker"}); err != nil {
		t.Fatalf("Record: %v", err)
	}

	for _, stmt := range []string{
		`UPDATE audit_events SET action = 'tampered'`,
		`DELETE FROM audit_events`,
		`TRUNCATE audit_events`,
	} {
		if _, err := pool.Exec(ctx, stmt); err == nil {
			t.Fatalf("%s: expected the database to reject it", stmt)
		}
	}

	var count int
	var action string
	if err := pool.QueryRow(ctx, `SELECT count(*), min(action) FROM audit_events`).Scan(&count, &action); err != nil {
		t.Fatal(err)
	}
	if count != 1 || action != "session.signed_in" {
		t.Fatalf("audit log changed: count=%d action=%q", count, action)
	}
}
