// Package model holds the transport domain types: routes and their scheduled
// departures with fare and capacity.
package model

import "github.com/google/uuid"

type Route struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	Origin         string    `json:"origin"`
	Destination    string    `json:"destination"`
}

type CreateRouteInput struct {
	Origin      string
	Destination string
}
