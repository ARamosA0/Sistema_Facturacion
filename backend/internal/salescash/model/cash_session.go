// Package model holds the sales and cash domain types: cash sessions, sales
// and the cash they move.
package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// CashSession field order matches the repository's column order. Each point
// of sale has one logical register, so at most one session is open per point.
type CashSession struct {
	ID             uuid.UUID  `json:"id"`
	OrganizationID uuid.UUID  `json:"organization_id"`
	PointOfSaleID  uuid.UUID  `json:"point_of_sale_id"`
	OpenedBy       uuid.UUID  `json:"opened_by"`
	OpeningAmount  int64      `json:"opening_amount"` // céntimos
	Currency       string     `json:"currency"`
	Status         string     `json:"status"`
	OpenedAt       time.Time  `json:"opened_at"`
	ClosedAt       *time.Time `json:"closed_at"`
	// Set at close; DifferenceAmount = DeclaredAmount - ExpectedAmount (negative: shortage).
	ExpectedAmount   *int64 `json:"expected_amount"`
	DeclaredAmount   *int64 `json:"declared_amount"`
	DifferenceAmount *int64 `json:"difference_amount"`
	// nil for registers opened before business days existed.
	BusinessDayID *uuid.UUID `json:"business_day_id"`
	// The worker who opened it or an owner; nil while open.
	ClosedBy *uuid.UUID `json:"closed_by"`
	// Set at close: its Yape/Plin sales, apart from the cash.
	DigitalSalesAmount *int64 `json:"digital_sales_amount"`
}

const SessionOpen = "open"

type OpenSessionInput struct {
	OpeningAmount int64
}

var ErrCashSessionClosed = errors.New("cash session closed")
