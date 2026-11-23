package contracts

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// CapacityReservation is the seats one sale holds on a departure.
type CapacityReservation struct {
	SaleID         uuid.UUID
	DepartureID    uuid.UUID
	RouteID        uuid.UUID
	Passengers     int
	UnitFareAmount int64 // the departure's fare, in céntimos
	Currency       string
	// Labels for reports, which never read transport tables.
	RouteOrigin      string
	RouteDestination string
	DepartureAt      time.Time
}

var (
	ErrInsufficientCapacity = errors.New("insufficient capacity")
	ErrDepartureNotSellable = errors.New("departure not sellable") // departed or not scheduled
)

// CapacityGateway reserves departure seats inside the caller's transaction, so
// a sale and its seats commit or roll back together. transport implements it;
// the caller has already authorized the seller for orgID.
type CapacityGateway interface {
	// Reserve is idempotent by saleID: a retry returns the original reservation.
	// A missing departure or one of another organization is ErrNotFound.
	Reserve(ctx context.Context, tx pgx.Tx, orgID, departureID, saleID uuid.UUID, passengers int) (CapacityReservation, error)
	// Release frees a sale's seats once. Only the future cancellation workflow
	// may call it, after its policy is approved.
	Release(ctx context.Context, tx pgx.Tx, orgID, saleID uuid.UUID) error
}
