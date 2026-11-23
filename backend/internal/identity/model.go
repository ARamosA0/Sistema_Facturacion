// Package identity owns organizations, points of sale, users, sessions and
// the authorization rules that isolate tenants.
package identity

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin  Role = "admin"  // platform operator: no organization, access to all
	RoleOwner  Role = "owner"  // full access to its own organization
	RoleWorker Role = "worker" // assigned to exactly one point of sale
)

// Principal is the authenticated actor, always derived from the session and
// never from data sent by the client.
type Principal struct {
	UserID         uuid.UUID     `json:"user_id"`
	Role           Role          `json:"role"`
	OrganizationID uuid.NullUUID `json:"organization_id"`
	PointOfSaleID  uuid.NullUUID `json:"point_of_sale_id"`
	SessionID      uuid.UUID     `json:"-"`
}

type Session struct {
	Token     string // opaque; only its SHA-256 digest is stored
	ExpiresAt time.Time
	Principal Principal
}

type Organization struct {
	ID        uuid.UUID `json:"id"`
	LegalName string    `json:"legal_name"`
	TaxID     *string   `json:"tax_id"`
}

type PointOfSale struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	Name           string    `json:"name"`
}

type User struct {
	ID             uuid.UUID     `json:"id"`
	OrganizationID uuid.NullUUID `json:"organization_id"`
	Email          string        `json:"email"`
	Role           Role          `json:"role"`
	PointOfSaleID  uuid.NullUUID `json:"point_of_sale_id"`
}

type CreateOrganizationInput struct {
	LegalName     string
	TaxID         *string
	OwnerEmail    string
	OwnerPassword string
}

type CreateWorkerInput struct {
	Email         string
	Password      string
	PointOfSaleID uuid.UUID
}

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthenticated    = errors.New("unauthenticated")
	ErrForbidden          = errors.New("forbidden")
	ErrNotFound           = errors.New("not found")
	ErrConflict           = errors.New("conflict")
)

// ValidationError names the request field that is invalid.
type ValidationError struct{ Field string }

func (e ValidationError) Error() string { return "invalid field: " + e.Field }

// RequestMeta carries audit context for the current request.
type RequestMeta struct {
	RequestID string
	Origin    string
}

type metaKey struct{}

func WithRequestMeta(ctx context.Context, m RequestMeta) context.Context {
	return context.WithValue(ctx, metaKey{}, m)
}

func requestMeta(ctx context.Context) RequestMeta {
	m, _ := ctx.Value(metaKey{}).(RequestMeta)
	if m.Origin == "" {
		m.Origin = "internal"
	}
	return m
}
