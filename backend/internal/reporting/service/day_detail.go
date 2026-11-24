package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/repository"
)

// DayDetail is one business day with every register, open or closed, and its Z document once stored.
func (s *Service) DayDetail(ctx context.Context, p contracts.Principal, orgID, dayID uuid.UUID) (model.DayDetail, error) {
	if err := authorizeReports(p, orgID); err != nil {
		return model.DayDetail{}, err
	}
	day, err := repository.FindDay(ctx, s.pool, orgID, dayID)
	if err != nil {
		return model.DayDetail{}, err
	}
	registers, err := repository.DayCashSessions(ctx, s.pool, orgID, dayID)
	if err != nil {
		return model.DayDetail{}, err
	}
	rows, err := repository.DailySales(ctx, s.pool, orgID, dayID)
	if err != nil {
		return model.DayDetail{}, err
	}
	detail := model.DayDetail{Day: day, CashSessions: registers, Totals: totalsOf(rows)}
	z, err := repository.FindDocumentByDay(ctx, s.pool, orgID, dayID)
	switch {
	case err == nil:
		detail.ZDocumentID = &z.ID
	case !errors.Is(err, contracts.ErrNotFound):
		return model.DayDetail{}, err
	}
	return detail, nil
}
