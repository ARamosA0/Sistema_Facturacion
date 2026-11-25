package secrets

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
)

// Querier is satisfied by *pgxpool.Pool and pgx.Tx: a module stores a secret in
// the same transaction as the configuration that names it.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Store keeps sealed secrets in integration_secrets.
type Store struct {
	db  Querier
	env *Envelope
}

func NewStore(db Querier, env *Envelope) *Store { return &Store{db: db, env: env} }

// Put stores the secret, replacing the one under the same reference (rotation).
func (s *Store) Put(ctx context.Context, ref Reference, plaintext []byte) error {
	sealed, err := s.env.Seal(ref, plaintext)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO integration_secrets (organization_id, name, wrapped_key, ciphertext)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (organization_id, name)
		DO UPDATE SET wrapped_key = excluded.wrapped_key, ciphertext = excluded.ciphertext, updated_at = now()`,
		ref.OrganizationID, ref.Name, sealed.WrappedKey, sealed.Ciphertext)
	return err
}

// Get opens the secret; contracts.ErrNotFound when the organization has none by that name.
func (s *Store) Get(ctx context.Context, ref Reference) ([]byte, error) {
	var sealed Sealed
	err := s.db.QueryRow(ctx, `
		SELECT wrapped_key, ciphertext FROM integration_secrets WHERE organization_id = $1 AND name = $2`,
		ref.OrganizationID, ref.Name).Scan(&sealed.WrappedKey, &sealed.Ciphertext)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, contracts.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.env.Open(ref, sealed)
}
