package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/model"
)

const departureColumns = `id, organization_id, route_id, departure_at, fare_amount, currency, capacity, sold_count, status`

// InsertDeparture reports a route of another organization as an invalid
// route_id, exactly like a missing one.
func InsertDeparture(ctx context.Context, q querier, orgID uuid.UUID, in model.CreateDepartureInput) (model.Departure, error) {
	rows, _ := q.Query(ctx, `
		INSERT INTO departures (organization_id, route_id, departure_at, fare_amount, capacity)
		VALUES ($1, $2, $3, $4, $5) RETURNING `+departureColumns,
		orgID, in.RouteID, in.DepartureAt, in.FareAmount, in.Capacity)
	d, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.Departure])
	if pgCode(err) == pgForeignKeyViolation {
		return model.Departure{}, contracts.ValidationError{Field: "route_id"}
	}
	return d, err
}

func ListDepartures(ctx context.Context, q querier, orgID uuid.UUID, f model.DepartureFilter) ([]model.Departure, error) {
	rows, _ := q.Query(ctx, `
		SELECT `+departureColumns+` FROM departures
		WHERE organization_id = $1
		  AND ($2::timestamptz IS NULL OR departure_at >= $2)
		  AND ($3::timestamptz IS NULL OR departure_at < $3)
		ORDER BY departure_at, id`, orgID, f.From, f.To)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.Departure])
}

func ListSellableDepartures(ctx context.Context, q querier, orgID uuid.UUID) ([]model.SellableDeparture, error) {
	rows, _ := q.Query(ctx, `
		SELECT d.id, d.organization_id, d.route_id, d.departure_at, d.fare_amount, d.currency, d.capacity,
		       d.sold_count, d.status, r.origin, r.destination
		FROM departures d JOIN routes r ON r.organization_id = d.organization_id AND r.id = d.route_id
		WHERE d.organization_id = $1 AND d.status = 'scheduled' AND d.departure_at > now()
		ORDER BY d.departure_at, d.id`, orgID)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.SellableDeparture])
}

func FindDeparture(ctx context.Context, q querier, orgID, id uuid.UUID) (model.Departure, error) {
	rows, _ := q.Query(ctx, `SELECT `+departureColumns+` FROM departures WHERE organization_id = $1 AND id = $2`, orgID, id)
	d, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.Departure])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Departure{}, contracts.ErrNotFound
	}
	return d, err
}
