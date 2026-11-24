// Package handler exposes the transport use cases over HTTP. cmd/api hands
// Routes to identity, which mounts them under /organizations/{orgID} behind
// its session and tenant checks; the service authorizes again.
package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/service"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }

// Routes registers paths relative to /organizations/{orgID}.
func (h *Handler) Routes(r chi.Router) {
	r.Get("/routes", h.listRoutes)
	r.Post("/routes", h.createRoute)
	r.Get("/departures", h.listDepartures)
	r.Get("/departures/sellable", h.listSellableDepartures)
	r.Post("/departures", h.createDeparture)
	r.Get("/departures/{departureID}/drivers", h.departureDrivers)
	r.Put("/departures/{departureID}/drivers/{driverID}", h.assignDriver)
	r.Delete("/departures/{departureID}/drivers/{driverID}", h.unassignDriver)
	r.Get("/drivers", h.listDrivers)
	r.Post("/drivers", h.createDriver)
	r.Patch("/drivers/{driverID}", h.updateDriver)
}

func orgParam(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return uuid.Nil, false
	}
	return id, true
}
