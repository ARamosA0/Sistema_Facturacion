// Package model holds the reporting read models.
package model

import (
	"time"

	"github.com/google/uuid"
)

// DailySalesFilter selects one business day. Without it (uuid.Nil), the most
// recent day of PointOfSaleID, or of the organization when that is uuid.Nil too.
type DailySalesFilter struct {
	BusinessDayID uuid.UUID
	PointOfSaleID uuid.UUID
}

// DailySalesRow field order matches the repository's column order. Amounts in céntimos.
type DailySalesRow struct {
	PointOfSaleID    uuid.UUID  `json:"point_of_sale_id"`
	RouteID          uuid.UUID  `json:"route_id"`
	DepartureID      uuid.UUID  `json:"departure_id"`
	PaymentMethod    string     `json:"payment_method"`
	SalesCount       int        `json:"sales_count"`
	PassengerCount   int        `json:"passenger_count"`
	TotalAmount      int64      `json:"total_amount"`
	RouteOrigin      string     `json:"route_origin"`
	RouteDestination string     `json:"route_destination"`
	DepartureAt      *time.Time `json:"departure_at"`
}

type DailySalesTotals struct {
	SalesCount     int   `json:"sales_count"`
	PassengerCount int   `json:"passenger_count"`
	TotalAmount    int64 `json:"total_amount"`
}

// DailySalesReport is one business day's sales; BusinessDayID is nil while
// the point (or organization) has no business day yet.
type DailySalesReport struct {
	BusinessDayID *uuid.UUID       `json:"business_day_id"`
	Rows          []DailySalesRow  `json:"rows"`
	Totals        DailySalesTotals `json:"totals"`
}
