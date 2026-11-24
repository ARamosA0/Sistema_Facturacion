package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/model"
)

type driverBody struct {
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	DNI              string `json:"dni"`
	LicenseNumber    string `json:"license_number"`
	LicenseCategory  string `json:"license_category"`
	LicenseExpiresOn string `json:"license_expires_on"`
	Phone            string `json:"phone"`
}

func (h *Handler) listDrivers(w http.ResponseWriter, r *http.Request) {
	orgID, ok := orgParam(w, r)
	if !ok {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	list, err := h.svc.ListDrivers(r.Context(), p, orgID)
	httpx.Respond(w, r, http.StatusOK, list, err)
}

func (h *Handler) createDriver(w http.ResponseWriter, r *http.Request) {
	orgID, ok := orgParam(w, r)
	if !ok {
		return
	}
	var body driverBody
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	d, err := h.svc.CreateDriver(r.Context(), p, orgID, model.DriverInput(body))
	httpx.Respond(w, r, http.StatusCreated, d, err)
}

func (h *Handler) updateDriver(w http.ResponseWriter, r *http.Request) {
	orgID, driverID, ok := ids(w, r, "driverID")
	if !ok {
		return
	}
	var body struct {
		driverBody
		Active bool `json:"active"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	d, err := h.svc.UpdateDriver(r.Context(), p, orgID, driverID, model.UpdateDriverInput{DriverInput: model.DriverInput(body.driverBody), Active: body.Active})
	httpx.Respond(w, r, http.StatusOK, d, err)
}

func (h *Handler) departureDrivers(w http.ResponseWriter, r *http.Request) {
	orgID, departureID, ok := ids(w, r, "departureID")
	if !ok {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	list, err := h.svc.DepartureDrivers(r.Context(), p, orgID, departureID)
	httpx.Respond(w, r, http.StatusOK, list, err)
}

func (h *Handler) assignDriver(w http.ResponseWriter, r *http.Request) {
	h.changeDriver(w, r, h.svc.AssignDriver)
}

func (h *Handler) unassignDriver(w http.ResponseWriter, r *http.Request) {
	h.changeDriver(w, r, h.svc.UnassignDriver)
}

func (h *Handler) changeDriver(w http.ResponseWriter, r *http.Request,
	change func(ctx context.Context, p contracts.Principal, orgID, departureID, driverID uuid.UUID) error) {
	orgID, departureID, ok := ids(w, r, "departureID")
	if !ok {
		return
	}
	driverID, err := uuid.Parse(chi.URLParam(r, "driverID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	switch err := change(r.Context(), p, orgID, departureID, driverID); {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, model.ErrDriverNotAssignable):
		httpx.WriteError(w, http.StatusConflict, "driver_not_assignable")
	case errors.Is(err, model.ErrDepartureNotEditable):
		httpx.WriteError(w, http.StatusConflict, "departure_not_editable")
	default:
		httpx.Fail(w, r, err)
	}
}

// ids parses the organization and one more UUID path parameter; a malformed one is not found.
func ids(w http.ResponseWriter, r *http.Request, param string) (orgID, id uuid.UUID, ok bool) {
	if orgID, ok = orgParam(w, r); !ok {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, param))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return uuid.Nil, uuid.Nil, false
	}
	return orgID, id, true
}
