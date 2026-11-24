package handler

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
)

func (h *Handler) createWorker(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email         string    `json:"email"`
		Password      string    `json:"password"`
		PointOfSaleID uuid.UUID `json:"point_of_sale_id"`
		profileBody
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	u, err := h.svc.CreateWorker(r.Context(), p, orgParam(r), model.CreateWorkerInput{
		Email: body.Email, Password: body.Password, PointOfSaleID: body.PointOfSaleID, Profile: body.profile(),
	})
	h.respond(w, r, http.StatusCreated, u, err)
}
