// Package repository holds the reporting SQL: only reporting's own projection
// tables, never another module's.
package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
)

func AddSale(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, businessDate string, s contracts.SaleConfirmed) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO daily_sales (organization_id, business_date, point_of_sale_id, route_id, departure_id,
			payment_method, sales_count, passenger_count, total_amount, route_origin, route_destination, departure_at)
		VALUES ($1, $2::date, $3, $4, $5, $6, 1, $7, $8, $9, $10, $11)
		ON CONFLICT (organization_id, business_date, point_of_sale_id, departure_id, payment_method) DO UPDATE SET
			sales_count = daily_sales.sales_count + 1,
			passenger_count = daily_sales.passenger_count + EXCLUDED.passenger_count,
			total_amount = daily_sales.total_amount + EXCLUDED.total_amount`,
		orgID, businessDate, s.PointOfSaleID, s.RouteID, s.DepartureID, s.PaymentMethod, s.PassengerCount, s.TotalAmount,
		s.RouteOrigin, s.RouteDestination, s.DepartureAt)
	return err
}

func DailySales(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, orgID uuid.UUID, f model.DailySalesFilter) ([]model.DailySalesRow, error) {
	point := uuid.NullUUID{UUID: f.PointOfSaleID, Valid: f.PointOfSaleID != uuid.Nil}
	rows, _ := q.Query(ctx, `
		SELECT point_of_sale_id, route_id, departure_id, payment_method, sales_count, passenger_count, total_amount,
		       route_origin, route_destination, departure_at
		FROM daily_sales
		WHERE organization_id = $1 AND business_date = $2::date AND ($3::uuid IS NULL OR point_of_sale_id = $3)
		ORDER BY point_of_sale_id, departure_at, departure_id, payment_method`, orgID, f.Date, point)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.DailySalesRow])
}
