// Package service holds the fiscal use cases. Only the owner configures the
// CPE issuers its organization submits through, and their order.
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/repository"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/secrets"
)

type Service struct {
	pool     *pgxpool.Pool
	env      *secrets.Envelope
	adapters map[string]model.Adapter // by provider name; an unknown name is rejected, never replaced
	// Files keeps an accepted document's XML, CDR and PDF; the worker sets it (S3).
	Files interface {
		Put(ctx context.Context, key string, data []byte, contentType string) error
	}
}

func New(pool *pgxpool.Pool, env *secrets.Envelope, adapters map[string]model.Adapter) *Service {
	return &Service{pool: pool, env: env, adapters: adapters}
}

// Configure stores the issuer's credentials (when given), whether it is enabled
// and its priority. The response and the audit trail never carry the credentials.
func (s *Service) Configure(ctx context.Context, p contracts.Principal, orgID uuid.UUID, provider string, in model.ConfigureInput) (model.Config, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleOwner); err != nil {
		return model.Config{}, err
	}
	adapter, ok := s.adapters[provider]
	switch {
	case !ok:
		return model.Config{}, contracts.ValidationError{Field: "provider"}
	case in.Priority < 1 || in.Priority > 100:
		return model.Config{}, contracts.ValidationError{Field: "priority"}
	}
	if in.Credentials != nil {
		if !bytes.HasPrefix(bytes.TrimSpace(in.Credentials), []byte("{")) {
			return model.Config{}, contracts.ValidationError{Field: "credentials"}
		}
		if _, err := adapter(in.Credentials); err != nil {
			return model.Config{}, contracts.ValidationError{Field: "credentials"}
		}
	}
	ref := secrets.Reference{OrganizationID: orgID, Name: "fiscal/" + provider}
	var cfg model.Config
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if in.Credentials != nil {
			if err := secrets.NewStore(tx, s.env).Put(ctx, ref, in.Credentials); err != nil {
				return err
			}
		}
		var err error
		if cfg, err = repository.UpsertIssuer(ctx, tx, orgID, provider, in, ref.Name); err != nil {
			return err
		}
		m := audit.RequestMetaFrom(ctx)
		after, _ := json.Marshal(map[string]any{
			"provider": provider, "enabled": in.Enabled, "priority": in.Priority, "credentials_replaced": in.Credentials != nil,
		})
		return audit.NewService(tx).Record(ctx, audit.Event{
			OrganizationID: orgID, ActorID: p.UserID, Action: "fiscal_issuer.configured",
			ResourceType: "fiscal_issuer", ResourceID: provider, RequestID: m.RequestID, Origin: m.Origin, After: after,
		})
	})
	return cfg, err
}

// IssuersFor builds the organization's enabled issuers in the order they are
// tried. An issuer configured without a registered adapter is an error: it is
// never skipped in favour of the next one.
func (s *Service) IssuersFor(ctx context.Context, orgID uuid.UUID) ([]model.Issuer, error) {
	enabled, err := repository.EnabledIssuers(ctx, s.pool, orgID)
	if err != nil {
		return nil, err
	}
	store := secrets.NewStore(s.pool, s.env)
	issuers := make([]model.Issuer, 0, len(enabled))
	for _, e := range enabled {
		adapter, ok := s.adapters[e.Provider]
		if !ok {
			return nil, fmt.Errorf("fiscal issuer %q is configured but has no registered adapter", e.Provider)
		}
		credentials, err := store.Get(ctx, secrets.Reference{OrganizationID: orgID, Name: e.SecretName})
		if err != nil {
			return nil, err
		}
		issuer, err := adapter(credentials)
		if err != nil {
			return nil, fmt.Errorf("fiscal issuer %q: stored credentials rejected: %w", e.Provider, err)
		}
		issuers = append(issuers, issuer)
	}
	return issuers, nil
}

// Issuers is what the owner sees: the adapters the platform offers and the
// issuers configured, never their credentials.
type Issuers struct {
	Available  []string       `json:"available"`
	Configured []model.Config `json:"configured"`
}

func (s *Service) ListIssuers(ctx context.Context, p contracts.Principal, orgID uuid.UUID) (Issuers, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleOwner, contracts.RoleAdmin); err != nil {
		return Issuers{}, err
	}
	configured, err := repository.ListIssuers(ctx, s.pool, orgID)
	return Issuers{Available: slices.Sorted(maps.Keys(s.adapters)), Configured: configured}, err
}

// DocumentOfSale follows a sale's document: a worker, of its own point's sales.
func (s *Service) DocumentOfSale(ctx context.Context, p contracts.Principal, orgID, saleID uuid.UUID) (repository.DocumentStatus, error) {
	if err := p.AuthorizeOrganization(orgID); err != nil {
		return repository.DocumentStatus{}, err
	}
	var pos *uuid.UUID
	if p.Role == contracts.RoleWorker {
		if !p.PointOfSaleID.Valid {
			return repository.DocumentStatus{}, contracts.ErrForbidden
		}
		pos = &p.PointOfSaleID.UUID
	}
	return repository.DocumentOfSale(ctx, s.pool, orgID, saleID, pos)
}

// Documents is the owner's history: the documents issued on day (YYYY-MM-DD, Peru), newest first.
func (s *Service) Documents(ctx context.Context, p contracts.Principal, orgID uuid.UUID, day string) ([]repository.DocumentRow, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleOwner); err != nil {
		return nil, err
	}
	from, err := time.ParseInLocation(time.DateOnly, day, time.FixedZone("America/Lima", -5*60*60))
	if err != nil {
		return nil, contracts.ValidationError{Field: "date"}
	}
	return repository.ListDocuments(ctx, s.pool, orgID, from, from.AddDate(0, 0, 1))
}
