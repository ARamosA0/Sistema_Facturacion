package contracts

import (
	"context"

	"github.com/google/uuid"
)

// CashRegisters tells identity whether a worker has an open register, without
// reading salescash's tables; salescash implements it and cmd/api wires it.
type CashRegisters interface {
	HasOpenCashSession(ctx context.Context, orgID, userID uuid.UUID) (bool, error)
}
