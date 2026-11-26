package handler

import (
	"context"
	"errors"
	"net"
	"net/http"
	"regexp"
	"slices"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/audit"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
)

// withMeta records request ID and client address for auditing. The direct
// peer address is used; forwarded headers are not trusted here.
func withMeta(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		ctx := audit.WithRequestMeta(r.Context(), audit.RequestMeta{RequestID: middleware.GetReqID(r.Context()), Origin: host})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (h *Handler) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(SessionCookie)
		if err != nil {
			httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated")
			return
		}
		p, err := h.svc.Authenticate(r.Context(), c.Value)
		if err != nil {
			clearSessionCookie(w)
			if !errors.Is(err, model.ErrUnauthenticated) {
				h.fail(w, r, err)
				return
			}
			httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated")
			return
		}
		ctx := contracts.WithPrincipal(r.Context(), p)
		ctx = contracts.WithPasswordCheck(ctx, func(ctx context.Context, password string) error {
			return h.svc.Reauthenticate(ctx, p, password)
		})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// organizationAccess hides organizations the principal cannot access and
// audits admin reads of any organization.
func (h *Handler) organizationAccess(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, _ := contracts.PrincipalFrom(r.Context())
		orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
		if err != nil || !p.CanAccessOrganization(orgID) {
			httpx.WriteError(w, http.StatusNotFound, "not_found")
			return
		}
		if !h.mayWrite(w, r, p, orgID) {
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

// whileSuspended are the writes a suspended organization keeps: closing the
// registers and days it has open, and paying its subscription.
var whileSuspended = regexp.MustCompile(`^/v1/organizations/[^/]+/((cash-sessions|business-days)/[^/]+/close|subscription(/.*)?)$`)

// mayWrite answers 402 to a write of a suspended organization, which may only
// read, close what is open and pay. The platform admin is not restricted.
func (h *Handler) mayWrite(w http.ResponseWriter, r *http.Request, p contracts.Principal, orgID uuid.UUID) bool {
	if h.svc.Subscriptions == nil || p.Role == model.RoleAdmin || r.Method == http.MethodGet || r.Method == http.MethodHead ||
		whileSuspended.MatchString(r.URL.Path) {
		return true
	}
	suspended, err := h.svc.Subscriptions.Suspended(r.Context(), orgID)
	if err != nil {
		h.fail(w, r, err)
		return false
	}
	if suspended {
		httpx.Fail(w, r, contracts.ErrSubscriptionSuspended)
	}
	return !suspended
}

// orgParam is only called after organizationAccess validated the parameter.
func orgParam(r *http.Request) uuid.UUID { return uuid.MustParse(chi.URLParam(r, "orgID")) }

// Require rejects requests whose principal does not have one of the roles.
func Require(roles ...model.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := contracts.PrincipalFrom(r.Context())
			if !ok {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated")
				return
			}
			if !slices.Contains(roles, p.Role) {
				httpx.WriteError(w, http.StatusForbidden, "forbidden")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
