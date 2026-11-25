package handler

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/model"
)

// recordSale requires an Idempotency-Key header: 201 for a new sale, 200 with
// the original sale for a retry.
func (h *Handler) recordSale(w http.ResponseWriter, r *http.Request) {
	orgID, ok := orgParam(w, r)
	if !ok {
		return
	}
	var body struct {
		CashSessionID  uuid.UUID `json:"cash_session_id"`
		DepartureID    uuid.UUID `json:"departure_id"`
		PassengerCount int       `json:"passenger_count"`
		PaymentMethod  string    `json:"payment_method"` // optional: cash unless "yape_plin"
		// Required exactly when the owner enabled issuance for the worker's point.
		FiscalIssueChoice *struct {
			Kind             string `json:"kind"`
			CustomerDocument string `json:"customer_document"`
			CustomerName     string `json:"customer_name"`
		} `json:"fiscal_issue_choice"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	var fiscal *model.FiscalChoice
	if c := body.FiscalIssueChoice; c != nil {
		fiscal = &model.FiscalChoice{Kind: c.Kind, CustomerDocument: c.CustomerDocument, CustomerName: c.CustomerName}
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	sale, created, err := h.svc.RecordCashSale(r.Context(), p, orgID, r.Header.Get("Idempotency-Key"), model.CreateSaleInput{
		CashSessionID: body.CashSessionID, DepartureID: body.DepartureID, PassengerCount: body.PassengerCount,
		PaymentMethod: body.PaymentMethod, Fiscal: fiscal,
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httpx.WriteJSON(w, status, sale)
}

func (h *Handler) setFiscalSetting(w http.ResponseWriter, r *http.Request) {
	orgID, ok := orgParam(w, r)
	if !ok {
		return
	}
	var body struct {
		PointOfSaleID *uuid.UUID `json:"point_of_sale_id"` // null: the organization's setting
		IssueEnabled  bool       `json:"issue_enabled"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	setting, err := h.svc.SetFiscalSetting(r.Context(), p, orgID, body.PointOfSaleID, body.IssueEnabled)
	httpx.Respond(w, r, http.StatusOK, setting, err)
}

// effectiveIssuance answers for the worker's own point, or ?point_of_sale_id for an owner.
func (h *Handler) effectiveIssuance(w http.ResponseWriter, r *http.Request) {
	orgID, ok := orgParam(w, r)
	if !ok {
		return
	}
	var pos *uuid.UUID
	if raw := r.URL.Query().Get("point_of_sale_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			httpx.Fail(w, r, contracts.ValidationError{Field: "point_of_sale_id"})
			return
		}
		pos = &id
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	enabled, err := h.svc.EffectiveIssuance(r.Context(), p, orgID, pos)
	httpx.Respond(w, r, http.StatusOK, map[string]bool{"issue_enabled": enabled}, err)
}

func (h *Handler) listFiscalSettings(w http.ResponseWriter, r *http.Request) {
	orgID, ok := orgParam(w, r)
	if !ok {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	list, err := h.svc.ListFiscalSettings(r.Context(), p, orgID)
	httpx.Respond(w, r, http.StatusOK, list, err)
}
