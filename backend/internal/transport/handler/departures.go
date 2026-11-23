package handler

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/transport/model"
)

func (h *Handler) listDepartures(w http.ResponseWriter, r *http.Request) {
	orgID, ok := orgParam(w, r)
	if !ok {
		return
	}
	from, err := timeParam(r, "from")
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	to, err := timeParam(r, "to")
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	list, err := h.svc.ListDepartures(r.Context(), p, orgID, model.DepartureFilter{From: from, To: to})
	httpx.Respond(w, r, http.StatusOK, list, err)
}

func (h *Handler) createDeparture(w http.ResponseWriter, r *http.Request) {
	orgID, ok := orgParam(w, r)
	if !ok {
		return
	}
	var body struct {
		RouteID     uuid.UUID `json:"route_id"`
		DepartureAt time.Time `json:"departure_at"`
		FareAmount  int64     `json:"fare_amount"`
		Capacity    int       `json:"capacity"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	d, err := h.svc.CreateDeparture(r.Context(), p, orgID, model.CreateDepartureInput{
		RouteID: body.RouteID, DepartureAt: body.DepartureAt, FareAmount: body.FareAmount, Capacity: body.Capacity,
	})
	httpx.Respond(w, r, http.StatusCreated, d, err)
}

// timeParam reads an optional RFC 3339 query parameter.
func timeParam(r *http.Request, name string) (*time.Time, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return nil, contracts.ValidationError{Field: name}
	}
	return &t, nil
}

func (h *Handler) listSellableDepartures(w http.ResponseWriter, r *http.Request) {
	orgID, ok := orgParam(w, r)
	if !ok {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	list, err := h.svc.ListSellableDepartures(r.Context(), p, orgID)
	httpx.Respond(w, r, http.StatusOK, list, err)
}
