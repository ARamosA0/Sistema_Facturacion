// Package handler exposes the passenger-payment use cases over HTTP. cmd/api
// hands Routes to identity, which mounts them under /organizations/{orgID}.
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/service"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }

// Routes registers paths relative to /organizations/{orgID}.
func (h *Handler) Routes(r chi.Router) {
	r.Put("/passenger-payment-providers/{provider}", h.configure)
}

func (h *Handler) configure(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	var body struct {
		PointOfSaleID uuid.NullUUID   `json:"point_of_sale_id"`
		Enabled       bool            `json:"enabled"`
		Credentials   json.RawMessage `json:"credentials"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	cfg, err := h.svc.Configure(r.Context(), p, orgID, chi.URLParam(r, "provider"), model.ConfigureInput(body))
	httpx.Respond(w, r, http.StatusOK, cfg, err)
}
