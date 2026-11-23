package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// BusinessDay is the operational day of a point of sale, from its opening to
// its Z close. Field order matches the repository's column order.
type BusinessDay struct {
	ID             uuid.UUID  `json:"id"`
	OrganizationID uuid.UUID  `json:"organization_id"`
	PointOfSaleID  uuid.UUID  `json:"point_of_sale_id"`
	Status         string     `json:"status"`
	OpenedBy       uuid.UUID  `json:"opened_by"`
	OpenedAt       time.Time  `json:"opened_at"`
	ClosedBy       *uuid.UUID `json:"closed_by"`
	ClosedAt       *time.Time `json:"closed_at"`
}

const DayOpen = "open"

var (
	ErrBusinessDayOpen    = errors.New("business day already open")
	ErrBusinessDayNotOpen = errors.New("no open business day")
	ErrBusinessDayClosed  = errors.New("business day closed")
	ErrCashSessionOpen    = errors.New("cash session still open")
)
