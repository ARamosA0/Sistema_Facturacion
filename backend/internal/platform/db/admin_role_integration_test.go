//go:build integration

package db

import (
	"context"
	"testing"
)

func TestAdminRoleBelongsToNoOrganization(t *testing.T) {
	ctx := context.Background()
	pool := migratedPool(t)

	var orgID, posID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (legal_name) VALUES ('A') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO points_of_sale (organization_id, name) VALUES ($1, 'PA') RETURNING id`, orgID).Scan(&posID); err != nil {
		t.Fatal(err)
	}

	if _, err := pool.Exec(ctx, `INSERT INTO users (organization_id, email, password_hash, role)
		VALUES (NULL, 'admin@example.test', 'h', 'admin')`); err != nil {
		t.Fatalf("platform admin without organization must be accepted: %v", err)
	}

	invalid := []struct {
		name string
		org  *string
		role string
		pos  *string
	}{
		{"admin inside an organization", &orgID, "admin", nil},
		{"admin with point of sale", nil, "admin", &posID},
		{"owner without organization", nil, "owner", nil},
		{"worker without organization", nil, "worker", &posID},
	}
	for i, c := range invalid {
		t.Run(c.name, func(t *testing.T) {
			_, err := pool.Exec(ctx, `INSERT INTO users (organization_id, email, password_hash, role, point_of_sale_id)
				VALUES ($1, $2, 'h', $3, $4)`, c.org, "invalid"+string(rune('a'+i))+"@example.test", c.role, c.pos)
			if err == nil {
				t.Fatal("expected a constraint violation")
			}
		})
	}
}

func TestSessionsAcceptAdminsAndRequireAnExistingUser(t *testing.T) {
	ctx := context.Background()
	pool := migratedPool(t)

	var adminID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (organization_id, email, password_hash, role)
		VALUES (NULL, 'admin@example.test', 'h', 'admin') RETURNING id`).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	insertSession := `INSERT INTO sessions (user_id, token_digest, expires_at)
		VALUES ($1, $2, now() + interval '1 hour')`
	if _, err := pool.Exec(ctx, insertSession, adminID, make([]byte, 32)); err != nil {
		t.Fatalf("admin session must be accepted: %v", err)
	}
	digest := make([]byte, 32)
	digest[0] = 1
	if _, err := pool.Exec(ctx, insertSession, "00000000-0000-0000-0000-000000000000", digest); err == nil {
		t.Fatal("session for a non-existent user must be rejected")
	}
}
