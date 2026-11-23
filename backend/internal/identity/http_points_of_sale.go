package identity

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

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
