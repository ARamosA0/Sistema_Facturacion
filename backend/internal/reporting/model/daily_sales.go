// Package model holds the reporting read models.
package model

import (
	"time"

	"github.com/google/uuid"
)

// DailySalesFilter selects one Peru calendar day (YYYY-MM-DD, empty = today)
// and optionally one point of sale (uuid.Nil = every point).
type DailySalesFilter struct {
	Date          string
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
	DepartureAt      *time.Time `json:"departure_at"` // nil for rows projected before labels existed
}

type DailySalesTotals struct {
	SalesCount     int   `json:"sales_count"`
	PassengerCount int   `json:"passenger_count"`
	TotalAmount    int64 `json:"total_amount"`
}

type DailySalesReport struct {
	Date   string           `json:"date"`
	Rows   []DailySalesRow  `json:"rows"`
	Totals DailySalesTotals `json:"totals"`
}
