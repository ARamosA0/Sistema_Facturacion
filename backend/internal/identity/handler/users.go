package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
)

// profileBody is the personal data a user form sends.
type profileBody struct {
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	DNI       *string `json:"dni"`
	Phone     *string `json:"phone"`
}

func (b profileBody) profile() model.Profile {
	return model.Profile{FirstName: b.FirstName, LastName: b.LastName, DNI: b.DNI, Phone: b.Phone}
}

// userParam parses the userID path parameter; a malformed one is not found.
func userParam(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
	}
	return id, err == nil
}

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	var pointID uuid.UUID
	if v := r.URL.Query().Get("point_of_sale_id"); v != "" {
		var err error
		if pointID, err = uuid.Parse(v); err != nil {
			httpx.Fail(w, r, model.ValidationError{Field: "point_of_sale_id"})
			return
		}
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	users, err := h.svc.ListUsers(r.Context(), p, orgParam(r), pointID)
	h.respond(w, r, http.StatusOK, users, err)
}

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request) {
	id, ok := userParam(w, r)
	if !ok {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	u, err := h.svc.GetUser(r.Context(), p, orgParam(r), id)
	h.respond(w, r, http.StatusOK, u, err)
}

func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := userParam(w, r)
	if !ok {
		return
	}
	var body struct {
		profileBody
		PointOfSaleID *uuid.UUID `json:"point_of_sale_id"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	u, err := h.svc.UpdateUser(r.Context(), p, orgParam(r), id, model.UpdateUserInput{Profile: body.profile(), PointOfSaleID: body.PointOfSaleID})
	h.respond(w, r, http.StatusOK, u, err)
}

func (h *Handler) deactivateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := userParam(w, r)
	if !ok {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	u, err := h.svc.DeactivateUser(r.Context(), p, orgParam(r), id)
	h.respond(w, r, http.StatusOK, u, err)
}

func (h *Handler) reactivateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := userParam(w, r)
	if !ok {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	u, err := h.svc.ReactivateUser(r.Context(), p, orgParam(r), id)
	h.respond(w, r, http.StatusOK, u, err)
}

func (h *Handler) createOwner(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		profileBody
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	u, err := h.svc.CreateOwner(r.Context(), p, orgParam(r), model.CreateOwnerInput{Email: body.Email, Password: body.Password, Profile: body.profile()})
	h.respond(w, r, http.StatusCreated, u, err)
}
