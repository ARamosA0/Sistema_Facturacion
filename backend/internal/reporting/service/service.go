// Package service holds the reporting use cases: read projections fed by
// domain events. Reporting never reads or writes another module's tables.
package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
)

type Service struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// Consume is the worker's entry point for every published event (at least
// once); events reporting does not project are ignored.
func (s *Service) Consume(ctx context.Context, e contracts.Event) error {
	switch e.Name {
	case contracts.EventSaleConfirmed:
		return s.projectSale(ctx, e)
	case contracts.EventBusinessDayOpened:
		return s.projectDayOpened(ctx, e)
	case contracts.EventBusinessDayClosed:
		return s.projectDayClosed(ctx, e)
	case contracts.EventCashSessionOpened:
		return s.projectCashSessionOpened(ctx, e)
	case contracts.EventCashSessionClosed:
		return s.projectCashSessionClosed(ctx, e)
	}
	return nil
}

// authorizeReports lets owners and admins read the organization's sales and
// closes; an admin needs a recent password confirmation.
func authorizeReports(p contracts.Principal, orgID uuid.UUID) error {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleAdmin, contracts.RoleOwner); err != nil {
		return err
	}
	if p.Role == contracts.RoleAdmin && !p.RecentlyReauthenticated(time.Now()) {
		return contracts.ErrReauthenticationRequired
	}
	return nil
}

// lima is Peru's time zone (UTC-5 without daylight saving since 1994), used
// to print times on documents.
// shortcut: one zone for every organization; store a zone per organization if the platform leaves Peru.
var lima = time.FixedZone("America/Lima", -5*60*60)
