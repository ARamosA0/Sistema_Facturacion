package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/outbox"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/repository"
)

const dailySalesConsumer = "reporting.daily_sales"

func (s *Service) projectSale(ctx context.Context, e contracts.Event) error {
	var sale contracts.SaleConfirmed
	if err := json.Unmarshal(e.Payload, &sale); err != nil {
		return fmt.Errorf("decode event %s: %w", e.ID, err)
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		first, err := outbox.FirstDelivery(ctx, tx, dailySalesConsumer, e.ID)
		if err != nil || !first {
			return err
		}
		return repository.AddSale(ctx, tx, e.OrganizationID, BusinessDate(e.OccurredAt), sale)
	})
}

// DailySales groups one day's sales by point of sale, route, departure and
// payment method. A worker sees only its own point; owners and admins see
// every point of the organization and may filter one.
func (s *Service) DailySales(ctx context.Context, p contracts.Principal, orgID uuid.UUID, f model.DailySalesFilter) (model.DailySalesReport, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleAdmin, contracts.RoleOwner, contracts.RoleWorker); err != nil {
		return model.DailySalesReport{}, err
	}
	if p.Role == contracts.RoleWorker {
		if !p.PointOfSaleID.Valid || (f.PointOfSaleID != uuid.Nil && f.PointOfSaleID != p.PointOfSaleID.UUID) {
			return model.DailySalesReport{}, contracts.ErrForbidden
		}
		f.PointOfSaleID = p.PointOfSaleID.UUID
	}
	if f.Date == "" {
		f.Date = BusinessDate(time.Now())
	}
	if _, err := time.Parse(time.DateOnly, f.Date); err != nil {
		return model.DailySalesReport{}, contracts.ValidationError{Field: "date"}
	}
	rows, err := repository.DailySales(ctx, s.pool, orgID, f)
	if err != nil {
		return model.DailySalesReport{}, err
	}
	report := model.DailySalesReport{Date: f.Date, Rows: rows}
	for _, r := range rows {
		report.Totals.SalesCount += r.SalesCount
		report.Totals.PassengerCount += r.PassengerCount
		report.Totals.TotalAmount += r.TotalAmount
	}
	return report, nil
}
