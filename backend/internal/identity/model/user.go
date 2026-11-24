package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	UserActive   = "active"
	UserInactive = "inactive" // cannot sign in; its sessions were revoked
)

type User struct {
	ID             uuid.UUID     `json:"id"`
	OrganizationID uuid.NullUUID `json:"organization_id"`
	Email          string        `json:"email"`
	Role           Role          `json:"role"`
	PointOfSaleID  uuid.NullUUID `json:"point_of_sale_id"`
	FirstName      *string       `json:"first_name"`
	LastName       *string       `json:"last_name"`
	DNI            *string       `json:"dni"`
	Phone          *string       `json:"phone"`
	Status         string        `json:"status"`
	CreatedAt      time.Time     `json:"created_at"`
	DeactivatedAt  *time.Time    `json:"deactivated_at"`
}

// UserDetail adds what another module knows about the user.
type UserDetail struct {
	User
	HasOpenCashSession bool `json:"has_open_cash_session"`
}

// Profile is a user's personal data: optional in the API (existing users have
// none), validated when present, required by the forms.
type Profile struct {
	FirstName *string
	LastName  *string
	DNI       *string
	Phone     *string
}

type CreateWorkerInput struct {
	Email         string
	Password      string
	PointOfSaleID uuid.UUID
	Profile
}

type CreateOwnerInput struct {
	Email    string
	Password string
	Profile
}

// UpdateUserInput replaces the whole profile (nil clears a field); a nil
// PointOfSaleID keeps the worker's point.
type UpdateUserInput struct {
	Profile
	PointOfSaleID *uuid.UUID
}
