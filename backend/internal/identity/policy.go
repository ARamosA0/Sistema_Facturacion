package identity

import (
	"context"
	"net/http"
	"slices"

	"github.com/google/uuid"
)

type principalKey struct{}

func withPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFrom returns the authenticated principal set by the auth middleware.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

func (p Principal) canAccessOrganization(org uuid.UUID) bool {
	return p.Role == RoleAdmin || (p.OrganizationID.Valid && p.OrganizationID.UUID == org)
}

// authorizeOrganization: resources of an inaccessible organization are
// reported as missing so their existence is not revealed.
func (p Principal) authorizeOrganization(org uuid.UUID, roles ...Role) error {
	if !p.canAccessOrganization(org) {
		return ErrNotFound
	}
	if len(roles) > 0 && !slices.Contains(roles, p.Role) {
		return ErrForbidden
	}
	return nil
}

// Require rejects requests whose principal does not have one of the roles.
func Require(roles ...Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := PrincipalFrom(r.Context())
			if !ok {
				writeError(w, http.StatusUnauthorized, "unauthenticated")
				return
			}
			if !slices.Contains(roles, p.Role) {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
