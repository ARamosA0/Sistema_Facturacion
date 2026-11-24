package model

import (
	"errors"

	"github.com/google/uuid"
)

// LicenseCategories are Peru's class A licenses, the ones for passenger transport.
var LicenseCategories = []string{"A-I", "A-IIa", "A-IIb", "A-IIIa", "A-IIIb", "A-IIIc"}

// Driver field order matches the repository's column order. Drivers are not
// platform users. LicenseExpiresOn is a date, YYYY-MM-DD.
type Driver struct {
	ID               uuid.UUID `json:"id"`
	OrganizationID   uuid.UUID `json:"organization_id"`
	FirstName        string    `json:"first_name"`
	LastName         string    `json:"last_name"`
	DNI              string    `json:"dni"`
	LicenseNumber    string    `json:"license_number"`
	LicenseCategory  string    `json:"license_category"`
	LicenseExpiresOn string    `json:"license_expires_on"`
	Phone            string    `json:"phone"`
	Active           bool      `json:"active"`
}

type DriverInput struct {
	FirstName        string
	LastName         string
	DNI              string
	LicenseNumber    string
	LicenseCategory  string
	LicenseExpiresOn string
	Phone            string
}

// UpdateDriverInput replaces the whole driver; Active false keeps it out of new assignments.
type UpdateDriverInput struct {
	DriverInput
	Active bool
}

var (
	// ErrDriverNotAssignable: the driver is inactive or its license expires before the departure's date.
	ErrDriverNotAssignable = errors.New("driver not assignable")
	// ErrDepartureNotEditable: the departure is not scheduled or already left.
	ErrDepartureNotEditable = errors.New("departure not editable")
)
