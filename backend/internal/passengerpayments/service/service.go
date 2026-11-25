// Package service holds the passenger-payment use cases. Only the owner
// configures the merchant accounts; the platform never holds their funds.
package service

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/repository"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/secrets"
)

type Service struct {
	pool     *pgxpool.Pool
	env      *secrets.Envelope
	adapters map[string]model.Adapter // by provider name; an unknown name is rejected, never replaced
	// Sales reads and settles the sales this module charges; cmd/api sets it (salescash).
	Sales contracts.SalePayments
}

func New(pool *pgxpool.Pool, env *secrets.Envelope, adapters map[string]model.Adapter) *Service {
	return &Service{pool: pool, env: env, adapters: adapters}
}

// secretName: the organization's account, or one point's own.
func secretName(provider string, pos uuid.NullUUID) string {
	if pos.Valid {
		return "passenger-payments/" + provider + "/" + pos.UUID.String()
	}
	return "passenger-payments/" + provider
}

// Configure stores the account's credentials (when given) and whether it is
// enabled. The response and the audit trail never carry the credentials.
func (s *Service) Configure(ctx context.Context, p contracts.Principal, orgID uuid.UUID, provider string, in model.ConfigureInput) (model.Config, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleOwner); err != nil {
		return model.Config{}, err
	}
	adapter, ok := s.adapters[provider]
	if !ok {
		return model.Config{}, contracts.ValidationError{Field: "provider"}
	}
	if in.Credentials != nil {
		if !bytes.HasPrefix(bytes.TrimSpace(in.Credentials), []byte("{")) {
			return model.Config{}, contracts.ValidationError{Field: "credentials"}
		}
		if _, err := adapter(in.Credentials); err != nil {
			return model.Config{}, contracts.ValidationError{Field: "credentials"}
		}
	}
	ref := secrets.Reference{OrganizationID: orgID, Name: secretName(provider, in.PointOfSaleID)}
	var cfg model.Config
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if in.PointOfSaleID.Valid {
			ok, err := repository.PointOfSaleExists(ctx, tx, orgID, in.PointOfSaleID.UUID)
			if err != nil {
				return err
			}
			if !ok {
				return contracts.ValidationError{Field: "point_of_sale_id"}
			}
		}
		if in.Credentials != nil {
			if err := secrets.NewStore(tx, s.env).Put(ctx, ref, in.Credentials); err != nil {
				return err
			}
		}
		var err error
		if cfg, err = repository.UpsertProvider(ctx, tx, orgID, provider, in, ref.Name); err != nil {
			return err
		}
		m := audit.RequestMetaFrom(ctx)
		after, _ := json.Marshal(map[string]any{
			"provider": provider, "point_of_sale_id": in.PointOfSaleID, "enabled": in.Enabled, "credentials_replaced": in.Credentials != nil,
		})
		return audit.NewService(tx).Record(ctx, audit.Event{
			OrganizationID: orgID, ActorID: p.UserID, Action: "passenger_payment_provider.configured",
			ResourceType: "passenger_payment_provider", ResourceID: ref.Name, RequestID: m.RequestID, Origin: m.Origin, After: after,
		})
	})
	return cfg, err
}

// ProviderFor builds the adapter a point of sale charges through: its own
// enabled account, else the organization's; model.ErrNoProvider without one.
func (s *Service) ProviderFor(ctx context.Context, orgID, posID uuid.UUID) (model.Provider, error) {
	provider, name, err := repository.EnabledProvider(ctx, s.pool, orgID, posID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrNoProvider
	}
	if err != nil {
		return nil, err
	}
	return s.build(ctx, orgID, provider, name)
}

// build makes the named adapter with the credentials stored under secretName.
func (s *Service) build(ctx context.Context, orgID uuid.UUID, provider, secretName string) (model.Provider, error) {
	adapter, ok := s.adapters[provider]
	if !ok {
		return nil, fmt.Errorf("passenger payment provider %q is configured but has no registered adapter", provider)
	}
	credentials, err := secrets.NewStore(s.pool, s.env).Get(ctx, secrets.Reference{OrganizationID: orgID, Name: secretName})
	if err != nil {
		return nil, err
	}
	return adapter(credentials)
}

// Providers is what the owner sees: the adapters the platform offers and the
// accounts configured, never their credentials.
type Providers struct {
	Available  []string       `json:"available"`
	Configured []model.Config `json:"configured"`
}

func (s *Service) ListProviders(ctx context.Context, p contracts.Principal, orgID uuid.UUID) (Providers, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleOwner, contracts.RoleAdmin); err != nil {
		return Providers{}, err
	}
	configured, err := repository.ListProviders(ctx, s.pool, orgID)
	return Providers{Available: slices.Sorted(maps.Keys(s.adapters)), Configured: configured}, err
}

// CanCharge tells the worker whether its point has an enabled account it can charge through.
func (s *Service) CanCharge(ctx context.Context, p contracts.Principal, orgID uuid.UUID) (bool, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleWorker); err != nil || !p.PointOfSaleID.Valid {
		return false, cmp.Or(err, contracts.ErrForbidden)
	}
	provider, _, err := repository.EnabledProvider(ctx, s.pool, orgID, p.PointOfSaleID.UUID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	_, registered := s.adapters[provider]
	return registered, err
}
