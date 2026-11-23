package model

import (
	"time"

	"github.com/google/uuid"
)

// Sale field order matches the repository's column order. Amounts are in
// céntimos; the server takes the fare from the departure, never from the client.
type Sale struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	CashSessionID  uuid.UUID `json:"cash_session_id"`
	PointOfSaleID  uuid.UUID `json:"point_of_sale_id"`
	SellerID       uuid.UUID `json:"seller_id"`
	DepartureID    uuid.UUID `json:"departure_id"`
	PassengerCount int       `json:"passenger_count"`
	UnitFareAmount int64     `json:"unit_fare_amount"`
	TotalAmount    int64     `json:"total_amount"`
	Currency       string    `json:"currency"`
	PaymentMethod  string    `json:"payment_method"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

const PaymentMethodCash = "cash"

type CreateSaleInput struct {
	CashSessionID  uuid.UUID
	DepartureID    uuid.UUID
	PassengerCount int
}
