package identity

import (
	"net/http"

	"github.com/google/uuid"
)

func (h *Handler) createWorker(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email         string    `json:"email"`
		Password      string    `json:"password"`
		PointOfSaleID uuid.UUID `json:"point_of_sale_id"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	p, _ := PrincipalFrom(r.Context())
	u, err := h.svc.CreateWorker(r.Context(), p, orgParam(r), CreateWorkerInput{
		Email: body.Email, Password: body.Password, PointOfSaleID: body.PointOfSaleID,
	})
	h.respond(w, r, http.StatusCreated, u, err)
}
