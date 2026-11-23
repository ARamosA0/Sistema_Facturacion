//go:build integration

package db

import (
	"context"
	"errors"
	"io/fs"
	"testing"

	"github.com/golang-migrate/migrate/v4/source/iofs"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db/dbtest"
	"github.com/ARamosA0/Sistema_Facturacion/backend/migrations"
)

func migratedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := dbtest.EmptyDatabase(t)
	if err := Migrate(url); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	pool, err := Connect(context.Background(), url)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestMigrateEmptyDatabaseCreatesFirstOwnerPrerequisites(t *testing.T) {
	ctx := context.Background()
	pool := migratedPool(t)

	for _, table := range []string{"organizations", "points_of_sale", "users", "sessions", "audit_events"} {
		var exists bool
		if err := pool.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", "public."+table).Scan(&exists); err != nil || !exists {
			t.Fatalf("table %s missing (err=%v)", table, err)
		}
	}

	var orgID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (legal_name) VALUES ('Transportes Uno') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("insert organization: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users (organization_id, email, password_hash, role)
		VALUES ($1, 'owner@example.test', 'hash', 'owner')`, orgID); err != nil {
		t.Fatalf("insert first owner: %v", err)
	}
	var posID string
	if err := pool.QueryRow(ctx, `INSERT INTO points_of_sale (organization_id, name) VALUES ($1, 'Agencia Centro') RETURNING id`, orgID).Scan(&posID); err != nil {
		t.Fatalf("insert point of sale: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users (organization_id, email, password_hash, role, point_of_sale_id)
		VALUES ($1, 'worker@example.test', 'hash', 'worker', $2)`, orgID, posID); err != nil {
		t.Fatalf("insert worker: %v", err)
	}
}

func TestMigrateTwiceIsNoOp(t *testing.T) {
	url := dbtest.EmptyDatabase(t)
	if err := Migrate(url); err != nil {
		t.Fatalf("first Migrate: %v", err)
	}
	if err := Migrate(url); err != nil {
		t.Fatalf("second Migrate must be a no-op, got %v", err)
	}
	pool, err := Connect(context.Background(), url)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer pool.Close()
	var version int
	var dirty bool
	if err := pool.QueryRow(context.Background(), "SELECT version, dirty FROM schema_migrations").Scan(&version, &dirty); err != nil {
		t.Fatalf("read schema_migrations: %v", err)
	}
	if want := latestEmbeddedVersion(t); version != want || dirty {
		t.Fatalf("version=%d dirty=%v, want %d clean", version, dirty, want)
	}
}

func TestUserConstraintsRejectInvalidAssignments(t *testing.T) {
	ctx := context.Background()
	pool := migratedPool(t)

	var orgA, orgB, posA, posB string
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(pool.QueryRow(ctx, `INSERT INTO organizations (legal_name) VALUES ('A') RETURNING id`).Scan(&orgA))
	must(pool.QueryRow(ctx, `INSERT INTO organizations (legal_name) VALUES ('B') RETURNING id`).Scan(&orgB))
	must(pool.QueryRow(ctx, `INSERT INTO points_of_sale (organization_id, name) VALUES ($1, 'PA') RETURNING id`, orgA).Scan(&posA))
	must(pool.QueryRow(ctx, `INSERT INTO points_of_sale (organization_id, name) VALUES ($1, 'PB') RETURNING id`, orgB).Scan(&posB))
	_, err := pool.Exec(ctx, `INSERT INTO users (organization_id, email, password_hash, role) VALUES ($1, 'taken@example.test', 'h', 'owner')`, orgA)
	must(err)

	cases := []struct {
		name  string
		org   string
		email string
		role  string
		pos   *string
	}{
		{"worker without point of sale", orgA, "w1@example.test", "worker", nil},
		{"owner with point of sale", orgA, "o2@example.test", "owner", &posA},
		{"worker with point of another organization", orgA, "w2@example.test", "worker", &posB},
		{"email already used, different case", orgB, "TAKEN@example.test", "owner", nil},
		{"unknown role", orgA, "x@example.test", "superuser", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := pool.Exec(ctx, `INSERT INTO users (organization_id, email, password_hash, role, point_of_sale_id)
				VALUES ($1, $2, 'h', $3, $4)`, c.org, c.email, c.role, c.pos)
			if err == nil {
				t.Fatal("expected a constraint violation")
			}
		})
	}
}

// latestEmbeddedVersion returns the highest migration version shipped in the binary.
func latestEmbeddedVersion(t *testing.T) int {
	t.Helper()
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	v, err := src.First()
	if err != nil {
		t.Fatal(err)
	}
	for {
		next, err := src.Next(v)
		if errors.Is(err, fs.ErrNotExist) {
			return int(v)
		}
		if err != nil {
			t.Fatal(err)
		}
		v = next
	}
}
