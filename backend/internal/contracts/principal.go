package contracts

import (
	"context"
	"slices"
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
// never from data sent by the client. identity creates it; every domain reads it.
type Principal struct {
	UserID         uuid.UUID     `json:"user_id"`
	Role           Role          `json:"role"`
	OrganizationID uuid.NullUUID `json:"organization_id"`
	PointOfSaleID  uuid.NullUUID `json:"point_of_sale_id"`
	SessionID      uuid.UUID     `json:"-"`
	// ReauthenticatedAt is when the session last confirmed its password; zero if never.
	ReauthenticatedAt time.Time `json:"-"`
}

func (p Principal) CanAccessOrganization(org uuid.UUID) bool {
	return p.Role == RoleAdmin || (p.OrganizationID.Valid && p.OrganizationID.UUID == org)
}

// AuthorizeOrganization: resources of an inaccessible organization are
// reported as missing so their existence is not revealed.
func (p Principal) AuthorizeOrganization(org uuid.UUID, roles ...Role) error {
	if !p.CanAccessOrganization(org) {
		return ErrNotFound
	}
	if len(roles) > 0 && !slices.Contains(roles, p.Role) {
		return ErrForbidden
	}
	return nil
}

type principalKey struct{}

// WithPrincipal is called only by identity's authentication middleware.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFrom returns the authenticated principal set by the auth middleware.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}
