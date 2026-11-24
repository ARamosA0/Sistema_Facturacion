package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/repository"
)

// HasOpenCashSession implements contracts.CashRegisters: whether the user has
// a register open that it opened.
func (s *Service) HasOpenCashSession(ctx context.Context, orgID, userID uuid.UUID) (bool, error) {
	return repository.HasOpenSessionOpenedBy(ctx, s.pool, orgID, userID)
}
