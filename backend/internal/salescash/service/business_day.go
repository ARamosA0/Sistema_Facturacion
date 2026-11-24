package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/outbox"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/repository"
)

// OpenBusinessDay opens the operational day of the worker's point of sale. A
// point whose previous day has no Z yet cannot open another.
func (s *Service) OpenBusinessDay(ctx context.Context, p contracts.Principal, orgID uuid.UUID) (model.BusinessDay, error) {
	posID, err := sellerPoint(p, orgID)
	if err != nil {
		return model.BusinessDay{}, err
	}
	var day model.BusinessDay
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		var err error
		if day, err = repository.InsertDay(ctx, tx, orgID, posID, p.UserID); err != nil {
			return err
		}
		if err := enqueue(ctx, tx, contracts.EventBusinessDayOpened, orgID, day.ID, contracts.BusinessDayOpened{
			BusinessDayID: day.ID, PointOfSaleID: day.PointOfSaleID, OpenedBy: day.OpenedBy, OpenedAt: day.OpenedAt,
		}); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, orgID, "business_day.opened", "business_day", day.ID, day))
	})
	return day, err
}

// CurrentBusinessDay returns the open day of the worker's point of sale.
func (s *Service) CurrentBusinessDay(ctx context.Context, p contracts.Principal, orgID uuid.UUID) (model.BusinessDay, error) {
	posID, err := sellerPoint(p, orgID)
	if err != nil {
		return model.BusinessDay{}, err
	}
	return repository.FindOpenDay(ctx, s.pool, orgID, posID)
}

// CloseBusinessDay is the Z close: any worker of the day's point closes it,
// confirming its password, once every register of the day had its X close,
// and publishes the day's snapshot.
func (s *Service) CloseBusinessDay(ctx context.Context, p contracts.Principal, orgID, dayID uuid.UUID, password string) (contracts.BusinessDayClosed, error) {
	posID, err := sellerPoint(p, orgID)
	if err != nil {
		return contracts.BusinessDayClosed{}, err
	}
	if err := confirmPassword(ctx, password); err != nil {
		return contracts.BusinessDayClosed{}, err
	}
	var z contracts.BusinessDayClosed
	err = s.inTx(ctx, func(tx pgx.Tx, a *audit.Service) error {
		day, err := repository.LockDayForClose(ctx, tx, orgID, dayID)
		switch {
		case err != nil:
			return err
		case day.PointOfSaleID != posID:
			return contracts.ErrForbidden
		case day.Status != model.DayOpen:
			return model.ErrBusinessDayClosed
		}
		open, err := repository.CountOpenSessions(ctx, tx, orgID, dayID)
		if err != nil {
			return err
		}
		if open > 0 {
			return model.ErrCashSessionOpen
		}
		shifts, err := repository.DayShifts(ctx, tx, orgID, dayID)
		if err != nil {
			return err
		}
		if day, err = repository.CloseDay(ctx, tx, orgID, dayID, p.UserID); err != nil {
			return err
		}
		z = contracts.BusinessDayClosed{
			BusinessDayID: day.ID, PointOfSaleID: day.PointOfSaleID, OpenedBy: day.OpenedBy, OpenedAt: day.OpenedAt,
			ClosedBy: p.UserID, ClosedAt: *day.ClosedAt, Shifts: shifts, Currency: "PEN", // registers accept only PEN
		}
		for _, x := range shifts {
			z.CashSalesAmount += x.CashSalesAmount
			z.ExpectedAmount += x.ExpectedAmount
			z.DeclaredAmount += x.DeclaredAmount
			z.DifferenceAmount += x.DifferenceAmount
			z.SalesCount += x.SalesCount
			z.PassengerCount += x.PassengerCount
		}
		if err := enqueue(ctx, tx, contracts.EventBusinessDayClosed, orgID, day.ID, z); err != nil {
			return err
		}
		return a.Record(ctx, event(ctx, p, orgID, "business_day.closed", "business_day", day.ID, day))
	})
	return z, err
}

// enqueue publishes payload as event name through the outbox of tx.
func enqueue(ctx context.Context, tx pgx.Tx, name string, orgID, aggregateID uuid.UUID, payload any) error {
	e, err := contracts.NewEvent(name, orgID, aggregateID, audit.RequestMetaFrom(ctx).RequestID, payload)
	if err != nil {
		return err
	}
	return outbox.Enqueue(ctx, tx, e)
}
