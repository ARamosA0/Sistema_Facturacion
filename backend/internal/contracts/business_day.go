package contracts

import (
	"time"

	"github.com/google/uuid"
)

// Business day events: a point of sale opens its operational day by hand and
// closes it with the Z close.
const (
	EventBusinessDayOpened = "business_day_opened"
	EventBusinessDayClosed = "business_day_closed"
)

// BusinessDayOpened is the business_day_opened payload.
type BusinessDayOpened struct {
	BusinessDayID uuid.UUID `json:"business_day_id"`
	PointOfSaleID uuid.UUID `json:"point_of_sale_id"`
	OpenedBy      uuid.UUID `json:"opened_by"`
	OpenedAt      time.Time `json:"opened_at"`
}

// BusinessDayClosed is the immutable Z snapshot: the day's X closes in
// opening order and their sums. Amounts in céntimos; DifferenceAmount =
// DeclaredAmount - ExpectedAmount (negative: shortage).
type BusinessDayClosed struct {
	BusinessDayID    uuid.UUID           `json:"business_day_id"`
	PointOfSaleID    uuid.UUID           `json:"point_of_sale_id"`
	OpenedBy         uuid.UUID           `json:"opened_by"`
	OpenedAt         time.Time           `json:"opened_at"`
	ClosedBy         uuid.UUID           `json:"closed_by"`
	ClosedAt         time.Time           `json:"closed_at"`
	Shifts           []CashSessionClosed `json:"shifts"`
	CashSalesAmount  int64               `json:"cash_sales_amount"`
	ExpectedAmount   int64               `json:"expected_amount"`
	DeclaredAmount   int64               `json:"declared_amount"`
	DifferenceAmount int64               `json:"difference_amount"`
	SalesCount       int                 `json:"sales_count"`
	PassengerCount   int                 `json:"passenger_count"`
	Currency         string              `json:"currency"`
}
