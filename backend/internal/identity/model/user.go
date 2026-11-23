package model

import "github.com/google/uuid"

type User struct {
	ID             uuid.UUID     `json:"id"`
	OrganizationID uuid.NullUUID `json:"organization_id"`
	Email          string        `json:"email"`
	Role           Role          `json:"role"`
	PointOfSaleID  uuid.NullUUID `json:"point_of_sale_id"`
}

type CreateWorkerInput struct {
	Email         string
	Password      string
	PointOfSaleID uuid.UUID
}
