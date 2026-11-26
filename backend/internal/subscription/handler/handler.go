// Package handler exposes the subscription over HTTP: the owner's routes go
// under /organizations/{orgID} (identity mounts them), the admin's plans at
// /v1/subscription-plans and the gateway's callbacks under /v1/webhooks.
package handler

import (
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/subscription/service"
)

const maxCallbackBytes = 64 << 10

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }

// Routes registers paths relative to /organizations/{orgID}.
func (h *Handler) Routes(r chi.Router) {
	r.Get("/subscription", h.subscription)
	r.Put("/subscription/plan", h.choosePlan)
	r.Post("/subscription/checkout", h.checkout)
}

// PlatformRoutes registers the admin's plan catalog relative to /v1, behind the session.
func (h *Handler) PlatformRoutes(r chi.Router) {
	r.Get("/subscription-plans", h.listPlans)
	r.Post("/subscription-plans", h.createPlan)
	r.Patch("/subscription-plans/{planID}", h.setPlanActive)
}

// Webhooks registers the gateway's callbacks relative to /v1/webhooks: no
// session, each one is verified by the gateway's signature.
func (h *Handler) Webhooks(r chi.Router) {
	r.Post("/subscription/{gateway}", h.webhook)
}

func orgID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
	}
	return id, err == nil
}

func (h *Handler) subscription(w http.ResponseWriter, r *http.Request) {
	org, ok := orgID(w, r)
	if !ok {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	s, err := h.svc.Subscription(r.Context(), p, org)
	httpx.Respond(w, r, http.StatusOK, s, err)
}

func (h *Handler) choosePlan(w http.ResponseWriter, r *http.Request) {
	org, ok := orgID(w, r)
	if !ok {
		return
	}
	var body struct {
		PlanID uuid.UUID `json:"plan_id"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	s, err := h.svc.ChoosePlan(r.Context(), p, org, body.PlanID)
	httpx.Respond(w, r, http.StatusOK, s, err)
}

func (h *Handler) checkout(w http.ResponseWriter, r *http.Request) {
	org, ok := orgID(w, r)
	if !ok {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	url, err := h.svc.StartCheckout(r.Context(), p, org)
	if errors.Is(err, model.ErrNoGateway) {
		httpx.WriteError(w, http.StatusServiceUnavailable, "no_gateway")
		return
	}
	httpx.Respond(w, r, http.StatusCreated, map[string]string{"checkout_url": url}, err)
}

func (h *Handler) listPlans(w http.ResponseWriter, r *http.Request) {
	p, _ := contracts.PrincipalFrom(r.Context())
	plans, err := h.svc.ListPlans(r.Context(), p)
	httpx.Respond(w, r, http.StatusOK, plans, err)
}

func (h *Handler) createPlan(w http.ResponseWriter, r *http.Request) {
	var in model.PlanInput
	if !httpx.DecodeJSON(w, r, &in) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	plan, err := h.svc.CreatePlan(r.Context(), p, in)
	httpx.Respond(w, r, http.StatusCreated, plan, err)
}

func (h *Handler) setPlanActive(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "planID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	var body struct {
		Active bool `json:"active"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	plan, err := h.svc.SetPlanActive(r.Context(), p, id, body.Active)
	httpx.Respond(w, r, http.StatusOK, plan, err)
}

func (h *Handler) webhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxCallbackBytes))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_body")
		return
	}
	err = h.svc.HandleWebhook(r.Context(), chi.URLParam(r, "gateway"), r.Header, body)
	if errors.Is(err, model.ErrUnverified) {
		httpx.WriteError(w, http.StatusUnauthorized, "unverified")
		return
	}
	httpx.Respond(w, r, http.StatusOK, map[string]bool{"received": true}, err)
}
