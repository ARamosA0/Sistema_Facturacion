package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
)

func (h *Handler) listPointsOfSale(w http.ResponseWriter, r *http.Request) {
	p, _ := contracts.PrincipalFrom(r.Context())
	list, err := h.svc.ListPointsOfSale(r.Context(), p, orgParam(r))
	h.respond(w, r, http.StatusOK, list, err)
}

func (h *Handler) createPointOfSale(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	pos, err := h.svc.CreatePointOfSale(r.Context(), p, orgParam(r), body.Name)
	h.respond(w, r, http.StatusCreated, pos, err)
}

func (h *Handler) getPointOfSale(w http.ResponseWriter, r *http.Request) {
	posID, err := uuid.Parse(chi.URLParam(r, "posID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	pos, err := h.svc.GetPointOfSale(r.Context(), p, orgParam(r), posID)
	h.respond(w, r, http.StatusOK, pos, err)
}
