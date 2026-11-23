package handler

import (
	"net/http"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/model"
)

func (h *Handler) listRoutes(w http.ResponseWriter, r *http.Request) {
	orgID, ok := orgParam(w, r)
	if !ok {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	list, err := h.svc.ListRoutes(r.Context(), p, orgID)
	httpx.Respond(w, r, http.StatusOK, list, err)
}

func (h *Handler) createRoute(w http.ResponseWriter, r *http.Request) {
	orgID, ok := orgParam(w, r)
	if !ok {
		return
	}
	var body struct {
		Origin      string `json:"origin"`
		Destination string `json:"destination"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	route, err := h.svc.CreateRoute(r.Context(), p, orgID, model.CreateRouteInput{Origin: body.Origin, Destination: body.Destination})
	httpx.Respond(w, r, http.StatusCreated, route, err)
}
