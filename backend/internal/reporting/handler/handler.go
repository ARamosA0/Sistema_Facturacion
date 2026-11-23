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
	svc  *service.Service
	docs *service.Documents
}

func New(svc *service.Service, docs *service.Documents) *Handler {
	return &Handler{svc: svc, docs: docs}
}

// Routes registers paths relative to /organizations/{orgID}.
func (h *Handler) Routes(r chi.Router) {
	r.Get("/reports/daily-sales", h.dailySales)
	r.Get("/cash-sessions/{sessionID}/report", h.cashCloseStatus)
	r.Get("/documents/{documentID}/download", h.download)
}

// pathIDs parses the organization and one more UUID path parameter; a
// malformed ID is reported as not found.
func pathIDs(w http.ResponseWriter, r *http.Request, param string) (orgID, id uuid.UUID, ok bool) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err == nil && param != "" {
		id, err = uuid.Parse(chi.URLParam(r, param))
	}
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return uuid.Nil, uuid.Nil, false
	}
	return orgID, id, true
}

func (h *Handler) dailySales(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := pathIDs(w, r, "")
	if !ok {
		return
	}
	f := model.DailySalesFilter{Date: r.URL.Query().Get("date")}
	if v := r.URL.Query().Get("point_of_sale_id"); v != "" {
		var err error
		if f.PointOfSaleID, err = uuid.Parse(v); err != nil {
			httpx.Fail(w, r, contracts.ValidationError{Field: "point_of_sale_id"})
			return
		}
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	report, err := h.svc.DailySales(r.Context(), p, orgID, f)
	httpx.Respond(w, r, http.StatusOK, report, err)
}

func (h *Handler) cashCloseStatus(w http.ResponseWriter, r *http.Request) {
	orgID, sessionID, ok := pathIDs(w, r, "sessionID")
	if !ok {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	status, err := h.docs.Status(r.Context(), p, orgID, sessionID)
	httpx.Respond(w, r, http.StatusOK, status, err)
}

// download redirects to a short-lived signed link to the stored document.
func (h *Handler) download(w http.ResponseWriter, r *http.Request) {
	orgID, documentID, ok := pathIDs(w, r, "documentID")
	if !ok {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	url, err := h.docs.DownloadURL(r.Context(), p, orgID, documentID)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	http.Redirect(w, r, url, http.StatusFound)
}
