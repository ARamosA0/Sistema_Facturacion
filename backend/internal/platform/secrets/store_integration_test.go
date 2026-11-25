//go:build integration

package secrets_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/db/dbtest"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/secrets"
)

func setup(t *testing.T) (*pgxpool.Pool, *secrets.Envelope, uuid.UUID, uuid.UUID) {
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
	orgA, orgB := uuid.New(), uuid.New()
	if _, err := pool.Exec(context.Background(), `INSERT INTO organizations (id, legal_name) VALUES ($1, 'A'), ($2, 'B')`, orgA, orgB); err != nil {
		t.Fatalf("seed: %v", err)
	}
	key := make([]byte, 32)
	_, _ = rand.Read(key)
	env, err := secrets.NewEnvelope(key)
	if err != nil {
		t.Fatal(err)
	}
	return pool, env, orgA, orgB
}

func TestStoreKeepsOnlyCiphertextAndReplacesASecretOnRotation(t *testing.T) {
	pool, env, org, _ := setup(t)
	ctx := context.Background()
	store := secrets.NewStore(pool, env)
	ref := secrets.Reference{OrganizationID: org, Name: "fiscal/fake"}

	first := []byte(`{"api_key":"sk_first_secret"}`)
	if err := store.Put(ctx, ref, first); err != nil {
		t.Fatal(err)
	}
	if got, err := store.Get(ctx, ref); err != nil || !bytes.Equal(got, first) {
		t.Fatalf("Get = %q, %v", got, err)
	}
	var stored []byte
	if err := pool.QueryRow(ctx, `SELECT wrapped_key || ciphertext FROM integration_secrets WHERE organization_id = $1`, org).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(stored, []byte("sk_first_secret")) {
		t.Fatal("the database holds the plaintext")
	}

	second := []byte(`{"api_key":"sk_rotated_secret"}`)
	if err := store.Put(ctx, ref, second); err != nil {
		t.Fatal(err)
	}
	if got, _ := store.Get(ctx, ref); !bytes.Equal(got, second) {
		t.Fatalf("after rotation Get = %q", got)
	}
	var rows int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM integration_secrets`).Scan(&rows)
	if rows != 1 {
		t.Fatalf("rows = %d, want the rotated secret to replace the first", rows)
	}
}

func TestStoreKeepsEachSecretInsideItsOrganization(t *testing.T) {
	pool, env, orgA, orgB := setup(t)
	ctx := context.Background()
	store := secrets.NewStore(pool, env)
	if err := store.Put(ctx, secrets.Reference{OrganizationID: orgA, Name: "fiscal/fake"}, []byte("a")); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, secrets.Reference{OrganizationID: orgB, Name: "fiscal/fake"}); !errors.Is(err, contracts.ErrNotFound) {
		t.Fatalf("another organization's Get err = %v, want not found", err)
	}
	// A row moved to another organization no longer opens: the reference is bound into the ciphertext.
	if _, err := pool.Exec(ctx, `UPDATE integration_secrets SET organization_id = $1`, orgB); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, secrets.Reference{OrganizationID: orgB, Name: "fiscal/fake"}); err == nil {
		t.Fatal("a secret moved to another organization opened")
	}
}
