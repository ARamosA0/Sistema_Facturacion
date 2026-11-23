package identity

import (
	"errors"
	"net"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

// withMeta records request ID and client address for auditing. The direct
// peer address is used; forwarded headers are not trusted here.
func withMeta(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		ctx := WithRequestMeta(r.Context(), RequestMeta{RequestID: middleware.GetReqID(r.Context()), Origin: host})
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
			if !errors.Is(err, ErrUnauthenticated) {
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
		if err != nil || !p.canAccessOrganization(orgID) {
			writeError(w, http.StatusNotFound, "not_found")
			return
		}
		if p.Role == RoleAdmin && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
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
