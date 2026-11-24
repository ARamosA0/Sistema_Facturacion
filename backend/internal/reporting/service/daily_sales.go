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
		if err := repository.AddSale(ctx, tx, e.OrganizationID, sale); err != nil {
			return err
		}
		return repository.AddCashSessionSale(ctx, tx, e.OrganizationID, sale)
	})
}

// DailySales groups one business day's sales by route, departure and payment
// method; without a day it reports the most recent one. Owners and admins
// only: a worker sees its own register (MyCashSession).
func (s *Service) DailySales(ctx context.Context, p contracts.Principal, orgID uuid.UUID, f model.DailySalesFilter) (model.DailySalesReport, error) {
	if err := authorizeReports(p, orgID); err != nil {
		return model.DailySalesReport{}, err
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
	rows, err := repository.DailySales(ctx, s.pool, orgID, day.ID)
	if err != nil {
		return model.DailySalesReport{}, err
	}
	return model.DailySalesReport{BusinessDayID: &day.ID, Rows: rows, Totals: totalsOf(rows)}, nil
}

func totalsOf(rows []model.DailySalesRow) model.DailySalesTotals {
	var t model.DailySalesTotals
	for _, r := range rows {
		t.SalesCount += r.SalesCount
		t.PassengerCount += r.PassengerCount
		t.TotalAmount += r.TotalAmount
	}
	return t
}
