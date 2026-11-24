package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/repository"
)

// Both register projections are idempotent writes, so redelivery needs no dedup.
func (s *Service) projectCashSessionOpened(ctx context.Context, e contracts.Event) error {
	var o contracts.CashSessionOpened
	if err := json.Unmarshal(e.Payload, &o); err != nil {
		return fmt.Errorf("decode event %s: %w", e.ID, err)
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return repository.OpenCashSession(ctx, tx, e.OrganizationID, o) })
}

func (s *Service) projectCashSessionClosed(ctx context.Context, e contracts.Event) error {
	var c contracts.CashSessionClosed
	if err := json.Unmarshal(e.Payload, &c); err != nil {
		return fmt.Errorf("decode event %s: %w", e.ID, err)
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return repository.CloseCashSession(ctx, tx, e.OrganizationID, closer(c), c)
	})
}

// closer is who did the X close; events published before closed_by existed
// come from the only one who could close then: the opener.
func closer(c contracts.CashSessionClosed) uuid.UUID {
	if c.ClosedBy == uuid.Nil {
		return c.OpenedBy
	}
	return c.ClosedBy
}

// MyCashSession is the worker's open register or, without one, the last it
// opened, with its sales by route, departure and payment method. A worker
// sees no other register.
func (s *Service) MyCashSession(ctx context.Context, p contracts.Principal, orgID uuid.UUID) (model.CashSessionReport, error) {
	if err := p.AuthorizeOrganization(orgID, contracts.RoleWorker); err != nil {
		return model.CashSessionReport{}, err
	}
	report := model.CashSessionReport{Rows: []model.DailySalesRow{}}
	cs, err := repository.LatestCashSessionOpenedBy(ctx, s.pool, orgID, p.UserID)
	if errors.Is(err, contracts.ErrNotFound) {
		return report, nil
	}
	if err != nil {
		return model.CashSessionReport{}, err
	}
	if report.Rows, err = repository.CashSessionSales(ctx, s.pool, orgID, cs.ID); err != nil {
		return model.CashSessionReport{}, err
	}
	report.CashSession, report.Totals = &cs, totalsOf(report.Rows)
	return report, nil
}
