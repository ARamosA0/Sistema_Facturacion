package model

import "github.com/google/uuid"

type Organization struct {
	ID        uuid.UUID `json:"id"`
	LegalName string    `json:"legal_name"`
	TaxID     *string   `json:"tax_id"`
}

type CreateOrganizationInput struct {
	LegalName     string
	TaxID         *string
	OwnerEmail    string
	OwnerPassword string
}
