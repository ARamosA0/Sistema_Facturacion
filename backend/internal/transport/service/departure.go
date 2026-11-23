package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/repository"
)

// maxCapacity is far above any bus and keeps client values inside the integer column.
const maxCapacity = 1000

// CreateDeparture schedules a sellable departure in the future with a
// positive fare (céntimos) and capacity.
func (s *Service) CreateDeparture(ctx context.Context, p contracts.Principal, orgID uuid.UUID, in model.CreateDepartureInput) (model.Departure, error) {
	if err := p.AuthorizeOrganization(orgID, administrators...); err != nil {
		return model.Departure{}, err
	}
	switch {
	case in.RouteID == uuid.Nil:
		return model.Departure{}, contracts.ValidationError{Field: "route_id"}
	case !in.DepartureAt.After(time.Now()):
		return model.Departure{}, contracts.ValidationError{Field: "departure_at"}
	case in.FareAmount <= 0:
		return model.Departure{}, contracts.ValidationError{Field: "fare_amount"}
	case in.Capacity <= 0 || in.Capacity > maxCapacity:
		return model.Departure{}, contracts.ValidationError{Field: "capacity"}
	}
	var d model.Departure
	err := s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		var err error
		if d, err = repository.InsertDeparture(ctx, tx, orgID, in); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, orgID, "departure.created", "departure", d.ID, d))
	})
	return d, err
}

func (s *Service) ListDepartures(ctx context.Context, p contracts.Principal, orgID uuid.UUID, f model.DepartureFilter) ([]model.Departure, error) {
	if err := p.AuthorizeOrganization(orgID, administrators...); err != nil {
		return nil, err
	}
	return repository.ListDepartures(ctx, s.pool, orgID, f)
}

// ListSellableDepartures is what sellers choose from: every role of the
// organization may read it, including workers.
func (s *Service) ListSellableDepartures(ctx context.Context, p contracts.Principal, orgID uuid.UUID) ([]model.SellableDeparture, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleAdmin, contracts.RoleOwner, contracts.RoleWorker); err != nil {
		return nil, err
	}
	return repository.ListSellableDepartures(ctx, s.pool, orgID)
}
