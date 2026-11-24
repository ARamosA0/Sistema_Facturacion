package model

import "github.com/google/uuid"

type Organization struct {
	ID            uuid.UUID `json:"id"`
	LegalName     string    `json:"legal_name"`
	TaxID         *string   `json:"tax_id"`
	TradeName     *string   `json:"trade_name"`
	FiscalAddress *string   `json:"fiscal_address"`
	Department    *string   `json:"department"`
	Province      *string   `json:"province"`
	District      *string   `json:"district"`
	Ubigeo        *string   `json:"ubigeo"`
	Phone         *string   `json:"phone"`
	ContactEmail  *string   `json:"contact_email"`
}

type CreateOrganizationInput struct {
	LegalName     string
	TaxID         *string
	OwnerEmail    string
	OwnerPassword string
}

// OrganizationProfileInput replaces the commercial and contact data (nil
// clears a field). LegalName and TaxID nil keep their value; only an admin
// may change them.
type OrganizationProfileInput struct {
	LegalName     *string
	TaxID         *string
	TradeName     *string
	FiscalAddress *string
	Department    *string
	Province      *string
	District      *string
	Ubigeo        *string
	Phone         *string
	ContactEmail  *string
}
