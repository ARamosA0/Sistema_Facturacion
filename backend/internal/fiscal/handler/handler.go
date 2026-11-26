// Package handler exposes the fiscal use cases over HTTP. cmd/api hands Routes
// to identity, which mounts them under /organizations/{orgID}.
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/service"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }

// Routes registers paths relative to /organizations/{orgID}.
func (h *Handler) Routes(r chi.Router) {
	r.Put("/fiscal-issuers/{provider}", h.configure)
	r.Get("/fiscal-issuers", h.list)
	r.Get("/sales/{saleID}/fiscal-document", h.documentOfSale)
	r.Get("/fiscal-documents", h.documents)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	list, err := h.svc.ListIssuers(r.Context(), p, orgID)
	httpx.Respond(w, r, http.StatusOK, list, err)
}

func (h *Handler) documentOfSale(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	saleID, err2 := uuid.Parse(chi.URLParam(r, "saleID"))
	if err != nil || err2 != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	doc, err := h.svc.DocumentOfSale(r.Context(), p, orgID, saleID)
	httpx.Respond(w, r, http.StatusOK, doc, err)
}

func (h *Handler) configure(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	var body struct {
		Enabled     bool            `json:"enabled"`
		Priority    int             `json:"priority"`
		Credentials json.RawMessage `json:"credentials"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	cfg, err := h.svc.Configure(r.Context(), p, orgID, chi.URLParam(r, "provider"), model.ConfigureInput(body))
	httpx.Respond(w, r, http.StatusOK, cfg, err)
}

func (h *Handler) documents(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	list, err := h.svc.Documents(r.Context(), p, orgID, r.URL.Query().Get("date"))
	httpx.Respond(w, r, http.StatusOK, list, err)
}
