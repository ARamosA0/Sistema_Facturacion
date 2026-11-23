package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
)

// Reserve claims saleID before touching seats: a concurrent or repeated call
// with the same sale waits for, then finds, the original row instead of taking
// seats twice. The seats are taken by one conditional UPDATE, which PostgreSQL
// re-checks after waiting on the row lock, so sold_count never exceeds capacity.
func Reserve(ctx context.Context, tx pgx.Tx, orgID, departureID, saleID uuid.UUID, passengers int) (contracts.CapacityReservation, error) {
	tag, err := tx.Exec(ctx, `
		INSERT INTO capacity_reservations (sale_id, organization_id, departure_id, passengers)
		VALUES ($1, $2, $3, $4) ON CONFLICT (sale_id) DO NOTHING`, saleID, orgID, departureID, passengers)
	if pgCode(err) == pgForeignKeyViolation {
		return contracts.CapacityReservation{}, contracts.ErrNotFound
	}
	if err != nil {
		return contracts.CapacityReservation{}, err
	}
	if tag.RowsAffected() == 0 {
		return existingReservation(ctx, tx, orgID, departureID, saleID, passengers)
	}

	r := contracts.CapacityReservation{SaleID: saleID, DepartureID: departureID, Passengers: passengers}
	err = tx.QueryRow(ctx, `
		UPDATE departures d SET sold_count = d.sold_count + $3
		FROM routes rt
		WHERE d.organization_id = $1 AND d.id = $2
		  AND d.status = 'scheduled' AND d.departure_at > now()
		  AND d.sold_count + $3 <= d.capacity
		  AND rt.organization_id = d.organization_id AND rt.id = d.route_id
		RETURNING d.fare_amount, d.currency, d.route_id, rt.origin, rt.destination, d.departure_at`, orgID, departureID, passengers).
		Scan(&r.UnitFareAmount, &r.Currency, &r.RouteID, &r.RouteOrigin, &r.RouteDestination, &r.DepartureAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return contracts.CapacityReservation{}, whyNotReserved(ctx, tx, orgID, departureID)
	}
	return r, err
}

// whyNotReserved runs after the UPDATE matched nothing; the reservation's
// foreign key already proved the departure exists in orgID.
func whyNotReserved(ctx context.Context, tx pgx.Tx, orgID, departureID uuid.UUID) error {
	var sellable bool
	if err := tx.QueryRow(ctx, `SELECT status = 'scheduled' AND departure_at > now() FROM departures WHERE organization_id = $1 AND id = $2`,
		orgID, departureID).Scan(&sellable); err != nil {
		return err
	}
	if !sellable {
		return contracts.ErrDepartureNotSellable
	}
	return contracts.ErrInsufficientCapacity
}

// existingReservation returns the original reservation of a retried sale; a
// different request or a released sale under the same ID is a conflict.
func existingReservation(ctx context.Context, tx pgx.Tx, orgID, departureID, saleID uuid.UUID, passengers int) (contracts.CapacityReservation, error) {
	r := contracts.CapacityReservation{SaleID: saleID}
	var released bool
	err := tx.QueryRow(ctx, `
		SELECT r.departure_id, r.passengers, r.released_at IS NOT NULL, d.fare_amount, d.currency, d.route_id,
		       rt.origin, rt.destination, d.departure_at
		FROM capacity_reservations r
		JOIN departures d ON d.organization_id = r.organization_id AND d.id = r.departure_id
		JOIN routes rt ON rt.organization_id = d.organization_id AND rt.id = d.route_id
		WHERE r.sale_id = $1 AND r.organization_id = $2`, saleID, orgID).
		Scan(&r.DepartureID, &r.Passengers, &released, &r.UnitFareAmount, &r.Currency, &r.RouteID,
			&r.RouteOrigin, &r.RouteDestination, &r.DepartureAt)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (released || r.DepartureID != departureID || r.Passengers != passengers)) {
		return contracts.CapacityReservation{}, contracts.ErrConflict
	}
	return r, err
}

// Release frees the seats of saleID once; releasing again is a no-op.
func Release(ctx context.Context, tx pgx.Tx, orgID, saleID uuid.UUID) error {
	_, err := tx.Exec(ctx, `
		WITH released AS (
			UPDATE capacity_reservations SET released_at = now()
			WHERE organization_id = $1 AND sale_id = $2 AND released_at IS NULL
			RETURNING departure_id, passengers)
		UPDATE departures d SET sold_count = d.sold_count - r.passengers
		FROM released r WHERE d.organization_id = $1 AND d.id = r.departure_id`, orgID, saleID)
	return err
}
