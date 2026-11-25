// Package handler exposes the sales and cash use cases over HTTP. cmd/api hands
// Routes to identity, which mounts them under /organizations/{orgID} behind
// its session and tenant checks; the service authorizes again.
package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/service"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }

// Routes registers paths relative to /organizations/{orgID}.
func (h *Handler) Routes(r chi.Router) {
	r.Post("/business-days", h.openBusinessDay)
	r.Get("/business-days/current", h.currentBusinessDay)
	r.Post("/business-days/{dayID}/close", h.closeBusinessDay)
	r.Post("/cash-sessions", h.openSession)
	r.Get("/cash-sessions/current", h.currentSession)
	r.Post("/cash-sessions/{sessionID}/close", h.closeSession)
	r.Post("/sales", h.recordSale)
	r.Put("/fiscal-settings", h.setFiscalSetting)
	r.Get("/fiscal-settings/effective", h.effectiveIssuance)
	r.Get("/fiscal-settings", h.listFiscalSettings)
}

func orgParam(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return uuid.Nil, false
	}
	return id, true
}

// conflicts are salescash's own business conflicts and their error codes.
var conflicts = map[error]string{
	model.ErrCashSessionClosed:  "cash_session_closed",
	model.ErrCashSessionOpen:    "cash_session_open",
	model.ErrBusinessDayOpen:    "business_day_open",
	model.ErrBusinessDayNotOpen: "business_day_not_open",
	model.ErrBusinessDayClosed:  "business_day_closed",
	model.ErrPaymentsPending:    "payments_pending",
}

// fail maps salescash's own errors; the shared ones go through httpx.Fail.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	for target, code := range conflicts {
		if errors.Is(err, target) {
			httpx.WriteError(w, http.StatusConflict, code)
			return
		}
	}
	httpx.Fail(w, r, err)
}
