package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
)

const cashSessionSelect = `
	SELECT r.id, r.point_of_sale_id, r.business_day_id, r.opened_by, r.opened_at, r.opening_amount, r.status,
	       r.closed_by, r.closed_at, r.cash_sales_amount, r.expected_amount, r.declared_amount, r.difference_amount,
	       coalesce(sum(s.sales_count), 0)::int, coalesce(sum(s.passenger_count), 0)::int,
	       coalesce(sum(s.total_amount), 0)::bigint, d.id
	FROM reported_cash_sessions r
	LEFT JOIN cash_session_sales s ON s.organization_id = r.organization_id AND s.cash_session_id = r.id
	LEFT JOIN cash_close_documents d ON d.organization_id = r.organization_id AND d.cash_session_id = r.id`

// OpenCashSession is idempotent and never reopens a register already closed.
func OpenCashSession(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, o contracts.CashSessionOpened) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO reported_cash_sessions (id, organization_id, point_of_sale_id, business_day_id, opened_by, opened_at,
			opening_amount, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'open') ON CONFLICT (id) DO NOTHING`,
		o.CashSessionID, orgID, o.PointOfSaleID, o.BusinessDayID, o.OpenedBy, o.OpenedAt, o.OpeningAmount)
	return err
}

// CloseCashSession is idempotent; a register opened before its opening was
// published enters closed.
func CloseCashSession(ctx context.Context, tx pgx.Tx, orgID, closedBy uuid.UUID, c contracts.CashSessionClosed) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO reported_cash_sessions (id, organization_id, point_of_sale_id, business_day_id, opened_by, opened_at,
			opening_amount, status, closed_by, closed_at, cash_sales_amount, expected_amount, declared_amount, difference_amount)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'closed', $8, $9, $10, $11, $12, $13)
		ON CONFLICT (id) DO UPDATE SET status = 'closed', closed_by = EXCLUDED.closed_by, closed_at = EXCLUDED.closed_at,
			cash_sales_amount = EXCLUDED.cash_sales_amount, expected_amount = EXCLUDED.expected_amount,
			declared_amount = EXCLUDED.declared_amount, difference_amount = EXCLUDED.difference_amount`,
		c.CashSessionID, orgID, c.PointOfSaleID, c.BusinessDayID, c.OpenedBy, c.OpenedAt, c.OpeningAmount,
		closedBy, c.ClosedAt, c.CashSalesAmount, c.ExpectedAmount, c.DeclaredAmount, c.DifferenceAmount)
	return err
}

func AddCashSessionSale(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, s contracts.SaleConfirmed) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO cash_session_sales (organization_id, cash_session_id, point_of_sale_id, route_id, departure_id,
			payment_method, sales_count, passenger_count, total_amount, route_origin, route_destination, departure_at)
		VALUES ($1, $2, $3, $4, $5, $6, 1, $7, $8, $9, $10, $11)
		ON CONFLICT (organization_id, cash_session_id, departure_id, payment_method) DO UPDATE SET
			sales_count = cash_session_sales.sales_count + 1,
			passenger_count = cash_session_sales.passenger_count + EXCLUDED.passenger_count,
			total_amount = cash_session_sales.total_amount + EXCLUDED.total_amount`,
		orgID, s.CashSessionID, s.PointOfSaleID, s.RouteID, s.DepartureID, s.PaymentMethod, s.PassengerCount, s.TotalAmount,
		s.RouteOrigin, s.RouteDestination, s.DepartureAt)
	return err
}

// LatestCashSessionOpenedBy is the user's open register or, without one, the last it opened.
func LatestCashSessionOpenedBy(ctx context.Context, q querier, orgID, userID uuid.UUID) (model.CashSessionSummary, error) {
	rows, _ := q.Query(ctx, cashSessionSelect+`
		WHERE r.organization_id = $1 AND r.opened_by = $2
		GROUP BY r.id, d.id ORDER BY r.opened_at DESC, r.id DESC LIMIT 1`, orgID, userID)
	cs, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[model.CashSessionSummary])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.CashSessionSummary{}, contracts.ErrNotFound
	}
	return cs, err
}

func DayCashSessions(ctx context.Context, q querier, orgID, dayID uuid.UUID) ([]model.CashSessionSummary, error) {
	rows, _ := q.Query(ctx, cashSessionSelect+`
		WHERE r.organization_id = $1 AND r.business_day_id = $2
		GROUP BY r.id, d.id ORDER BY r.opened_at, r.id`, orgID, dayID)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.CashSessionSummary])
}

func CashSessionSales(ctx context.Context, q querier, orgID, sessionID uuid.UUID) ([]model.DailySalesRow, error) {
	rows, _ := q.Query(ctx, `
		SELECT point_of_sale_id, route_id, departure_id, payment_method, sales_count, passenger_count, total_amount,
		       route_origin, route_destination, departure_at
		FROM cash_session_sales
		WHERE organization_id = $1 AND cash_session_id = $2
		ORDER BY departure_at, departure_id, payment_method`, orgID, sessionID)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[model.DailySalesRow])
}
