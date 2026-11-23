package contracts

import (
	"time"

	"github.com/google/uuid"
)

// EventCashSessionClosed is published once a cash session is closed; its
// payload is the immutable snapshot the closing document is built from.
const EventCashSessionClosed = "cash_session_closed"

// CashSessionClosed is the cash_session_closed payload. Amounts in céntimos;
// DifferenceAmount = DeclaredAmount - ExpectedAmount (negative: shortage).
type CashSessionClosed struct {
	CashSessionID    uuid.UUID     `json:"cash_session_id"`
	BusinessDayID    uuid.NullUUID `json:"business_day_id"` // null for registers opened before business days
	PointOfSaleID    uuid.UUID     `json:"point_of_sale_id"`
	OpenedBy         uuid.UUID     `json:"opened_by"`
	OpenedAt         time.Time     `json:"opened_at"`
	ClosedAt         time.Time     `json:"closed_at"`
	OpeningAmount    int64         `json:"opening_amount"`
	CashSalesAmount  int64         `json:"cash_sales_amount"`
	ExpectedAmount   int64         `json:"expected_amount"`
	DeclaredAmount   int64         `json:"declared_amount"`
	DifferenceAmount int64         `json:"difference_amount"`
	SalesCount       int           `json:"sales_count"`
	PassengerCount   int           `json:"passenger_count"`
	Currency         string        `json:"currency"`
}
