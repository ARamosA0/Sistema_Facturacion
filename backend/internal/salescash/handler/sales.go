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
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	sale, created, err := h.svc.RecordCashSale(r.Context(), p, orgID, r.Header.Get("Idempotency-Key"), model.CreateSaleInput{
		CashSessionID: body.CashSessionID, DepartureID: body.DepartureID, PassengerCount: body.PassengerCount,
		PaymentMethod: body.PaymentMethod,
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
