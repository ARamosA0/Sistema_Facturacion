package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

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
	if sale.BusinessDayID == uuid.Nil {
		return nil // enqueued before business days existed: it belongs to no day
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		first, err := outbox.FirstDelivery(ctx, tx, dailySalesConsumer, e.ID)
		if err != nil || !first {
			return err
		}
		return repository.AddSale(ctx, tx, e.OrganizationID, sale)
	})
}

// DailySales groups one business day's sales by route, departure and payment
// method; without a day it reports the most recent one. A worker sees only
// its own point's days; owners and admins see every point's.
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
	var day model.BusinessDaySummary
	var err error
	if f.BusinessDayID == uuid.Nil {
		day, err = repository.LatestDay(ctx, s.pool, orgID, f.PointOfSaleID)
		if errors.Is(err, contracts.ErrNotFound) {
			return model.DailySalesReport{Rows: []model.DailySalesRow{}}, nil
		}
	} else {
		day, err = repository.FindDay(ctx, s.pool, orgID, f.BusinessDayID)
	}
	if err != nil {
		return model.DailySalesReport{}, err
	}
	if p.Role == contracts.RoleWorker && day.PointOfSaleID != f.PointOfSaleID {
		return model.DailySalesReport{}, contracts.ErrForbidden
	}
	rows, err := repository.DailySales(ctx, s.pool, orgID, day.ID)
	if err != nil {
		return model.DailySalesReport{}, err
	}
	report := model.DailySalesReport{BusinessDayID: &day.ID, Rows: rows}
	for _, r := range rows {
		report.Totals.SalesCount += r.SalesCount
		report.Totals.PassengerCount += r.PassengerCount
		report.Totals.TotalAmount += r.TotalAmount
	}
	return report, nil
}
