// Package handler exposes the passenger-payment use cases over HTTP. cmd/api
// hands Routes to identity, which mounts them under /organizations/{orgID}.
package handler

import (
	"encoding/json"
	"errors"
	"io"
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
	r.Post("/sales/{saleID}/payment-order", h.startPayment)
	r.Get("/sales/{saleID}/payment-order", h.orderOfSale)
	r.Get("/passenger-payment-providers", h.list)
	r.Get("/passenger-payment-providers/effective", h.canCharge)
	r.Get("/passenger-payment-orders", h.orders)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	list, err := h.svc.ListProviders(r.Context(), p, orgID)
	httpx.Respond(w, r, http.StatusOK, list, err)
}

func (h *Handler) canCharge(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	ok, err := h.svc.CanCharge(r.Context(), p, orgID)
	httpx.Respond(w, r, http.StatusOK, map[string]bool{"available": ok}, err)
}

func (h *Handler) orderOfSale(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	saleID, err2 := uuid.Parse(chi.URLParam(r, "saleID"))
	if err != nil || err2 != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	order, err := h.svc.OrderOfSale(r.Context(), p, orgID, saleID)
	httpx.Respond(w, r, http.StatusOK, order, err)
}

// Webhooks registers the providers' callbacks relative to /v1/webhooks. They
// carry no session: each is verified with its order's merchant credentials.
func (h *Handler) Webhooks(r chi.Router) {
	r.Post("/passenger-payments/{provider}/{orderID}", h.webhook)
}

// conflicts are this module's business conflicts and their error codes.
var conflicts = map[error]string{
	model.ErrNoProvider:              "no_payment_provider",
	contracts.ErrPaymentWindowClosed: "payment_window_closed",
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	for target, code := range conflicts {
		if errors.Is(err, target) {
			httpx.WriteError(w, http.StatusConflict, code)
			return
		}
	}
	httpx.Fail(w, r, err)
}

func (h *Handler) startPayment(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	saleID, err2 := uuid.Parse(chi.URLParam(r, "saleID"))
	if err != nil || err2 != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	order, created, err := h.svc.StartSalePayment(r.Context(), p, orgID, saleID)
	if err != nil {
		fail(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httpx.WriteJSON(w, status, order)
}

// maxCallbackBytes bounds a provider callback; real ones are a few hundred bytes.
const maxCallbackBytes = 64 << 10

func (h *Handler) webhook(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "orderID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxCallbackBytes))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_body")
		return
	}
	err = h.svc.HandleWebhook(r.Context(), chi.URLParam(r, "provider"), orderID, r.Header, body)
	if errors.Is(err, model.ErrUnverified) {
		httpx.WriteError(w, http.StatusUnauthorized, "unverified")
		return
	}
	httpx.Respond(w, r, http.StatusOK, map[string]bool{"received": true}, err)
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

func (h *Handler) orders(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	list, err := h.svc.Orders(r.Context(), p, orgID, r.URL.Query().Get("date"))
	httpx.Respond(w, r, http.StatusOK, list, err)
}
