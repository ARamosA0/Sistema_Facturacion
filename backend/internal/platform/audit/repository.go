package audit

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// Execer is satisfied by *pgxpool.Pool, *pgx.Conn and pgx.Tx.
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func insert(ctx context.Context, db Execer, e Event) error {
	_, err := db.Exec(ctx, `
		INSERT INTO audit_events
			(organization_id, actor_user_id, action, resource_type, resource_id, request_id, origin, before, after)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		nullUUID(e.OrganizationID), nullUUID(e.ActorID), e.Action, e.ResourceType,
		nullString(e.ResourceID), nullString(e.RequestID), e.Origin, nullJSON(e.Before), nullJSON(e.After))
	if err != nil {
		return fmt.Errorf("audit: insert event: %w", err)
	}
	return nil
}

func nullUUID(id uuid.UUID) any {
	if id == uuid.Nil {
		return nil
	}
	return id
}

func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullJSON(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return string(b)
}
