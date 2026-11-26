package contracts

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// Subscriptions answers what the platform subscription allows an
// organization; cmd/api wires the subscription module here.
type Subscriptions interface {
	// Suspended reports whether the organization may only read, close what is open and pay.
	Suspended(ctx context.Context, orgID uuid.UUID) (bool, error)
	// PointsOfSaleLimit is the chosen plan's limit of points of sale; 0 means none.
	PointsOfSaleLimit(ctx context.Context, orgID uuid.UUID) (int, error)
}

var (
	ErrSubscriptionSuspended = errors.New("subscription suspended")
	ErrPlanLimit             = errors.New("plan limit of points of sale reached")
)
