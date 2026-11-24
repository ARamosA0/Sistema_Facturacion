package model

import (
	"time"

	"github.com/google/uuid"
)

// CashSessionSummary is a register as reports show it: the X amounts are nil
// while it is open; its sales add up from the sales projection. Field order
// matches the repository's column order. Amounts in céntimos.
type CashSessionSummary struct {
	ID               uuid.UUID  `json:"id"`
	PointOfSaleID    uuid.UUID  `json:"point_of_sale_id"`
	BusinessDayID    *uuid.UUID `json:"business_day_id"`
	OpenedBy         uuid.UUID  `json:"opened_by"`
	OpenedAt         time.Time  `json:"opened_at"`
	OpeningAmount    int64      `json:"opening_amount"`
	Status           string     `json:"status"`
	ClosedBy         *uuid.UUID `json:"closed_by"`
	ClosedAt         *time.Time `json:"closed_at"`
	CashSalesAmount  *int64     `json:"cash_sales_amount"`
	ExpectedAmount   *int64     `json:"expected_amount"`
	DeclaredAmount   *int64     `json:"declared_amount"`
	DifferenceAmount *int64     `json:"difference_amount"`
	SalesCount       int        `json:"sales_count"`
	PassengerCount   int        `json:"passenger_count"`
	TotalAmount      int64      `json:"total_amount"`
	DocumentID       *uuid.UUID `json:"document_id"` // the X close PDF, once stored
}

// CashSessionReport is a worker's register and its sales; CashSession is nil
// while the worker never opened one.
type CashSessionReport struct {
	CashSession *CashSessionSummary `json:"cash_session"`
	Rows        []DailySalesRow     `json:"rows"`
	Totals      DailySalesTotals    `json:"totals"`
}

// DayDetail is one business day with every register, in opening order.
type DayDetail struct {
	Day          BusinessDaySummary   `json:"day"`
	CashSessions []CashSessionSummary `json:"cash_sessions"`
	ZDocumentID  *uuid.UUID           `json:"z_document_id"`
	Totals       DailySalesTotals     `json:"totals"`
}
