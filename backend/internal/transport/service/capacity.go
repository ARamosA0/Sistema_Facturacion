package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/repository"
)

var _ contracts.CapacityGateway = (*Service)(nil)

// Reserve takes seats of a sellable departure for saleID inside the caller's
// transaction (see contracts.CapacityGateway).
func (s *Service) Reserve(ctx context.Context, tx pgx.Tx, orgID, departureID, saleID uuid.UUID, passengers int) (contracts.CapacityReservation, error) {
	if passengers <= 0 || passengers > maxCapacity {
		return contracts.CapacityReservation{}, contracts.ValidationError{Field: "passenger_count"}
	}
	return repository.Reserve(ctx, tx, orgID, departureID, saleID, passengers)
}

// Release frees a sale's seats (see contracts.CapacityGateway). No endpoint
// calls it until the cancellation/credit-note policy is approved.
func (s *Service) Release(ctx context.Context, tx pgx.Tx, orgID, saleID uuid.UUID) error {
	return repository.Release(ctx, tx, orgID, saleID)
}
