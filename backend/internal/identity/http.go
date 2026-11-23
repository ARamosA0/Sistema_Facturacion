package identity

import (
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

const (
	SessionCookie = "sf_session"
	maxBodyBytes  = 1 << 20
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes mounts the identity endpoints on the /v1 router.
func (h *Handler) Routes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(withMeta)
		r.Post("/auth/sign-in", h.signIn)

		r.Group(func(r chi.Router) {
			r.Use(h.authenticate)
			r.Post("/auth/sign-out", h.signOut)
			r.Get("/me", h.me)
			r.With(Require(RoleAdmin)).Get("/organizations", h.listOrganizations)
			r.With(Require(RoleAdmin)).Post("/organizations", h.createOrganization)

			r.Route("/organizations/{orgID}", func(r chi.Router) {
				r.Use(h.organizationAccess)
				r.Get("/", h.getOrganization)
				r.With(Require(RoleAdmin, RoleOwner)).Get("/points-of-sale", h.listPointsOfSale)
				r.With(Require(RoleAdmin, RoleOwner)).Post("/points-of-sale", h.createPointOfSale)
				r.Get("/points-of-sale/{posID}", h.getPointOfSale)
				r.With(Require(RoleAdmin, RoleOwner)).Post("/workers", h.createWorker)
			})
		})
	})
}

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

func (h *Handler) signIn(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	s, err := h.svc.SignIn(r.Context(), body.Email, body.Password)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: SessionCookie, Value: s.Token, Path: "/", Expires: s.ExpiresAt,
		MaxAge: int(time.Until(s.ExpiresAt).Seconds()), Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	writeJSON(w, http.StatusOK, s.Principal)
}

func (h *Handler) signOut(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	if err := h.svc.SignOut(r.Context(), p); err != nil {
		h.fail(w, r, err)
		return
	}
	clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	writeJSON(w, http.StatusOK, p)
}

func (h *Handler) listOrganizations(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	orgs, err := h.svc.ListOrganizations(r.Context(), p)
	h.respond(w, r, http.StatusOK, orgs, err)
}

func (h *Handler) createOrganization(w http.ResponseWriter, r *http.Request) {
	var body struct {
		LegalName string  `json:"legal_name"`
		TaxID     *string `json:"tax_id"`
		Owner     struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		} `json:"owner"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	p, _ := PrincipalFrom(r.Context())
	org, owner, err := h.svc.CreateOrganization(r.Context(), p, CreateOrganizationInput{
		LegalName: body.LegalName, TaxID: body.TaxID, OwnerEmail: body.Owner.Email, OwnerPassword: body.Owner.Password,
	})
	h.respond(w, r, http.StatusCreated, map[string]any{"organization": org, "owner": owner}, err)
}

func (h *Handler) getOrganization(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	org, err := h.svc.GetOrganization(r.Context(), p, orgParam(r))
	h.respond(w, r, http.StatusOK, org, err)
}

func (h *Handler) listPointsOfSale(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	list, err := h.svc.ListPointsOfSale(r.Context(), p, orgParam(r))
	h.respond(w, r, http.StatusOK, list, err)
}

func (h *Handler) createPointOfSale(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	p, _ := PrincipalFrom(r.Context())
	pos, err := h.svc.CreatePointOfSale(r.Context(), p, orgParam(r), body.Name)
	h.respond(w, r, http.StatusCreated, pos, err)
}

func (h *Handler) getPointOfSale(w http.ResponseWriter, r *http.Request) {
	posID, err := uuid.Parse(chi.URLParam(r, "posID"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	p, _ := PrincipalFrom(r.Context())
	pos, err := h.svc.GetPointOfSale(r.Context(), p, orgParam(r), posID)
	h.respond(w, r, http.StatusOK, pos, err)
}

func (h *Handler) createWorker(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email         string    `json:"email"`
		Password      string    `json:"password"`
		PointOfSaleID uuid.UUID `json:"point_of_sale_id"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	p, _ := PrincipalFrom(r.Context())
	u, err := h.svc.CreateWorker(r.Context(), p, orgParam(r), CreateWorkerInput{
		Email: body.Email, Password: body.Password, PointOfSaleID: body.PointOfSaleID,
	})
	h.respond(w, r, http.StatusCreated, u, err)
}

// orgParam is only called after organizationAccess validated the parameter.
func orgParam(r *http.Request) uuid.UUID { return uuid.MustParse(chi.URLParam(r, "orgID")) }

func (h *Handler) respond(w http.ResponseWriter, r *http.Request, status int, v any, err error) {
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, status, v)
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var v ValidationError
	switch {
	case errors.As(err, &v):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "validation_failed", "field": v.Field})
	case errors.Is(err, ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "invalid_credentials")
	case errors.Is(err, ErrUnauthenticated):
		writeError(w, http.StatusUnauthorized, "unauthenticated")
	case errors.Is(err, ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found")
	case errors.Is(err, ErrConflict):
		writeError(w, http.StatusConflict, "conflict")
	default:
		slog.ErrorContext(r.Context(), "request failed", "error", err, "request_id", middleware.GetReqID(r.Context()))
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}

// decodeJSON accepts only JSON bodies (blocking simple cross-site form posts)
// and rejects unknown fields, so clients cannot smuggle tenant identifiers.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type")
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil || dec.More() {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return false
	}
	return true
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: SessionCookie, Value: "", Path: "/", MaxAge: -1, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}
