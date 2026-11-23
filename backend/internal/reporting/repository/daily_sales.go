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

func AddSale(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, s contracts.SaleConfirmed) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO daily_sales (organization_id, business_day_id, point_of_sale_id, route_id, departure_id,
			payment_method, sales_count, passenger_count, total_amount, route_origin, route_destination, departure_at)
		VALUES ($1, $2, $3, $4, $5, $6, 1, $7, $8, $9, $10, $11)
		ON CONFLICT (organization_id, business_day_id, departure_id, payment_method) DO UPDATE SET
			sales_count = daily_sales.sales_count + 1,
			passenger_count = daily_sales.passenger_count + EXCLUDED.passenger_count,
			total_amount = daily_sales.total_amount + EXCLUDED.total_amount`,
		orgID, s.BusinessDayID, s.PointOfSaleID, s.RouteID, s.DepartureID, s.PaymentMethod, s.PassengerCount, s.TotalAmount,
		s.RouteOrigin, s.RouteDestination, s.DepartureAt)
	return err
}

func DailySales(ctx context.Context, q querier, orgID, dayID uuid.UUID) ([]model.DailySalesRow, error) {
	rows, _ := q.Query(ctx, `
		SELECT point_of_sale_id, route_id, departure_id, payment_method, sales_count, passenger_count, total_amount,
		       route_origin, route_destination, departure_at
		FROM daily_sales
		WHERE organization_id = $1 AND business_day_id = $2
		ORDER BY departure_at, departure_id, payment_method`, orgID, dayID)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.DailySalesRow])
}
