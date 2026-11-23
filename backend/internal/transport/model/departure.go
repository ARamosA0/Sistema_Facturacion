package model

import (
	"time"

	"github.com/google/uuid"
)

// Departure field order matches the repository's column order.
type Departure struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	RouteID        uuid.UUID `json:"route_id"`
	DepartureAt    time.Time `json:"departure_at"`
	FareAmount     int64     `json:"fare_amount"` // minor units (céntimos)
	Currency       string    `json:"currency"`
	Capacity       int       `json:"capacity"`
	SoldCount      int       `json:"sold_count"`
	Status         string    `json:"status"` // only "scheduled" departures are sellable
}

type CreateDepartureInput struct {
	RouteID     uuid.UUID
	DepartureAt time.Time
	FareAmount  int64
	Capacity    int
}

// DepartureFilter bounds departure_at: From inclusive, To exclusive; nil means unbounded.
type DepartureFilter struct {
	From *time.Time
	To   *time.Time
}

// SellableDeparture is a scheduled departure that has not left yet, with its
// route, as sellers see it.
type SellableDeparture struct {
	Departure
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
}
