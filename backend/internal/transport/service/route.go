package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/repository"
)

func (s *Service) CreateRoute(ctx context.Context, p contracts.Principal, orgID uuid.UUID, in model.CreateRouteInput) (model.Route, error) {
	if err := p.AuthorizeOrganization(orgID, administrators...); err != nil {
		return model.Route{}, err
	}
	origin, destination := strings.TrimSpace(in.Origin), strings.TrimSpace(in.Destination)
	if origin == "" {
		return model.Route{}, contracts.ValidationError{Field: "origin"}
	}
	if destination == "" || strings.EqualFold(origin, destination) {
		return model.Route{}, contracts.ValidationError{Field: "destination"}
	}
	var r model.Route
	err := s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		var err error
		if r, err = repository.InsertRoute(ctx, tx, orgID, origin, destination); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, orgID, "route.created", "route", r.ID, r))
	})
	return r, err
}

func (s *Service) ListRoutes(ctx context.Context, p contracts.Principal, orgID uuid.UUID) ([]model.Route, error) {
	if err := p.AuthorizeOrganization(orgID, administrators...); err != nil {
		return nil, err
	}
	return repository.ListRoutes(ctx, s.pool, orgID)
}
