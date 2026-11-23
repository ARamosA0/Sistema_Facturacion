package contracts

import (
	"time"

	"github.com/google/uuid"
)

// EventSaleConfirmed is published once a sale and its payment are confirmed.
const EventSaleConfirmed = "sale_confirmed"

// SaleConfirmed is the sale_confirmed payload.
type SaleConfirmed struct {
	SaleID           uuid.UUID `json:"sale_id"`
	CashSessionID    uuid.UUID `json:"cash_session_id"`
	BusinessDayID    uuid.UUID `json:"business_day_id"`
	PointOfSaleID    uuid.UUID `json:"point_of_sale_id"`
	SellerID         uuid.UUID `json:"seller_id"`
	DepartureID      uuid.UUID `json:"departure_id"`
	RouteID          uuid.UUID `json:"route_id"`
	RouteOrigin      string    `json:"route_origin"`
	RouteDestination string    `json:"route_destination"`
	DepartureAt      time.Time `json:"departure_at"`
	PassengerCount   int       `json:"passenger_count"`
	TotalAmount      int64     `json:"total_amount"` // céntimos
	Currency         string    `json:"currency"`
	PaymentMethod    string    `json:"payment_method"`
}
