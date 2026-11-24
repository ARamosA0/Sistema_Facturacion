package model

import (
	"time"

	"github.com/google/uuid"
)

// BusinessDaySummary is a point of sale's operational day as reports list it.
// Field order matches the repository's column order.
type BusinessDaySummary struct {
	ID            uuid.UUID  `json:"id"`
	PointOfSaleID uuid.UUID  `json:"point_of_sale_id"`
	Status        string     `json:"status"`
	OpenedBy      uuid.UUID  `json:"opened_by"`
	OpenedAt      time.Time  `json:"opened_at"`
	ClosedBy      *uuid.UUID `json:"closed_by"`
	ClosedAt      *time.Time `json:"closed_at"`
	TotalAmount   int64      `json:"total_amount"` // céntimos sold in the day
}
