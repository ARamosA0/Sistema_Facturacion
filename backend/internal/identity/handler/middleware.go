package handler

import (
	"context"
	"errors"
	"net"
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/service"
)

// withMeta records request ID and client address for auditing. The direct
// peer address is used; forwarded headers are not trusted here.
func withMeta(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		ctx := service.WithRequestMeta(r.Context(), service.RequestMeta{RequestID: middleware.GetReqID(r.Context()), Origin: host})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (h *Handler) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(SessionCookie)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthenticated")
			return
		}
		p, err := h.svc.Authenticate(r.Context(), c.Value)
		if err != nil {
			clearSessionCookie(w)
			if !errors.Is(err, model.ErrUnauthenticated) {
				h.fail(w, r, err)
				return
			}
			writeError(w, http.StatusUnauthorized, "unauthenticated")
			return
		}
		next.ServeHTTP(w, r.WithContext(withPrincipal(r.Context(), p)))
	})
}

// organizationAccess hides organizations the principal cannot access and
// audits admin reads of any organization.
func (h *Handler) organizationAccess(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, _ := PrincipalFrom(r.Context())
		orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
		if err != nil || !p.CanAccessOrganization(orgID) {
			writeError(w, http.StatusNotFound, "not_found")
			return
		}
		if p.Role == model.RoleAdmin && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			if err := h.svc.RecordAdminAccess(r.Context(), p, orgID, r.Method, r.URL.Path); err != nil {
				h.fail(w, r, err)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// orgParam is only called after organizationAccess validated the parameter.
func orgParam(r *http.Request) uuid.UUID { return uuid.MustParse(chi.URLParam(r, "orgID")) }

type principalKey struct{}

func withPrincipal(ctx context.Context, p model.Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFrom returns the authenticated principal set by the auth middleware.
func PrincipalFrom(ctx context.Context) (model.Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(model.Principal)
	return p, ok
}

// Require rejects requests whose principal does not have one of the roles.
func Require(roles ...model.Role) func(http.Handler) http.Handler {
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
