package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/model"
)

const driverColumns = `id, organization_id, first_name, last_name, dni, license_number, license_category,
	license_expires_on::text, phone, active`

// InsertDriver reports a DNI already used in the organization as a conflict.
func InsertDriver(ctx context.Context, q querier, orgID uuid.UUID, in model.DriverInput) (model.Driver, error) {
	rows, _ := q.Query(ctx, `
		INSERT INTO drivers (organization_id, first_name, last_name, dni, license_number, license_category,
			license_expires_on, phone)
		VALUES ($1, $2, $3, $4, $5, $6, $7::date, $8) RETURNING `+driverColumns,
		orgID, in.FirstName, in.LastName, in.DNI, in.LicenseNumber, in.LicenseCategory, in.LicenseExpiresOn, in.Phone)
	return oneDriver(rows)
}

func UpdateDriver(ctx context.Context, q querier, orgID, id uuid.UUID, in model.UpdateDriverInput) (model.Driver, error) {
	rows, _ := q.Query(ctx, `
		UPDATE drivers SET first_name = $3, last_name = $4, dni = $5, license_number = $6, license_category = $7,
			license_expires_on = $8::date, phone = $9, active = $10, updated_at = now()
		WHERE organization_id = $1 AND id = $2 RETURNING `+driverColumns,
		orgID, id, in.FirstName, in.LastName, in.DNI, in.LicenseNumber, in.LicenseCategory, in.LicenseExpiresOn, in.Phone, in.Active)
	return oneDriver(rows)
}

// LockDriver share-locks the driver so it is not deactivated while being assigned.
func LockDriver(ctx context.Context, tx pgx.Tx, orgID, id uuid.UUID) (model.Driver, error) {
	rows, _ := tx.Query(ctx, `SELECT `+driverColumns+` FROM drivers WHERE organization_id = $1 AND id = $2 FOR SHARE`, orgID, id)
	return oneDriver(rows)
}

func FindDriverForUpdate(ctx context.Context, tx pgx.Tx, orgID, id uuid.UUID) (model.Driver, error) {
	rows, _ := tx.Query(ctx, `SELECT `+driverColumns+` FROM drivers WHERE organization_id = $1 AND id = $2 FOR UPDATE`, orgID, id)
	return oneDriver(rows)
}

func ListDrivers(ctx context.Context, q querier, orgID uuid.UUID) ([]model.Driver, error) {
	rows, _ := q.Query(ctx, `SELECT `+driverColumns+` FROM drivers WHERE organization_id = $1
		ORDER BY last_name, first_name, id`, orgID)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.Driver])
}

func DepartureDrivers(ctx context.Context, q querier, orgID, departureID uuid.UUID) ([]model.Driver, error) {
	rows, _ := q.Query(ctx, `SELECT `+driverColumns+` FROM drivers
		WHERE organization_id = $1
		  AND id IN (SELECT driver_id FROM departure_drivers WHERE organization_id = $1 AND departure_id = $2)
		ORDER BY last_name, first_name, id`, orgID, departureID)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.Driver])
}

// AssignDriver is idempotent; it reports whether the assignment is new.
func AssignDriver(ctx context.Context, tx pgx.Tx, orgID, departureID, driverID uuid.UUID) (bool, error) {
	tag, err := tx.Exec(ctx, `INSERT INTO departure_drivers (organization_id, departure_id, driver_id)
		VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, orgID, departureID, driverID)
	return tag.RowsAffected() == 1, err
}

// UnassignDriver reports whether the driver was assigned.
func UnassignDriver(ctx context.Context, tx pgx.Tx, orgID, departureID, driverID uuid.UUID) (bool, error) {
	tag, err := tx.Exec(ctx, `DELETE FROM departure_drivers WHERE organization_id = $1 AND departure_id = $2 AND driver_id = $3`,
		orgID, departureID, driverID)
	return tag.RowsAffected() == 1, err
}

func oneDriver(rows pgx.Rows) (model.Driver, error) {
	d, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.Driver])
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return model.Driver{}, contracts.ErrNotFound
	case pgCode(err) == pgUniqueViolation:
		return model.Driver{}, contracts.ErrConflict
	}
	return d, err
}
