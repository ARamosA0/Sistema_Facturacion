// Package handler exposes the reports over HTTP. cmd/api hands Routes to
// identity, which mounts them under /organizations/{orgID} behind its session
// and tenant checks; the service authorizes again.
package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/service"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }

// Routes registers paths relative to /organizations/{orgID}.
func (h *Handler) Routes(r chi.Router) {
	r.Get("/reports/daily-sales", h.dailySales)
}

func (h *Handler) dailySales(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	f := model.DailySalesFilter{Date: r.URL.Query().Get("date")}
	if v := r.URL.Query().Get("point_of_sale_id"); v != "" {
		if f.PointOfSaleID, err = uuid.Parse(v); err != nil {
			httpx.Fail(w, r, contracts.ValidationError{Field: "point_of_sale_id"})
			return
		}
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	report, err := h.svc.DailySales(r.Context(), p, orgID, f)
	httpx.Respond(w, r, http.StatusOK, report, err)
}
