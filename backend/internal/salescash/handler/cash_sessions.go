package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/salescash/model"
)

func (h *Handler) openSession(w http.ResponseWriter, r *http.Request) {
	orgID, ok := orgParam(w, r)
	if !ok {
		return
	}
	var body struct {
		OpeningAmount int64 `json:"opening_amount"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	s, err := h.svc.OpenSession(r.Context(), p, orgID, model.OpenSessionInput{OpeningAmount: body.OpeningAmount})
	if err != nil {
		fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, s)
}

func (h *Handler) closeSession(w http.ResponseWriter, r *http.Request) {
	orgID, ok := orgParam(w, r)
	if !ok {
		return
	}
	sessionID, err := uuid.Parse(chi.URLParam(r, "sessionID"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found")
		return
	}
	var body struct {
		DeclaredAmount int64  `json:"declared_amount"`
		Password       string `json:"password"`
	}
	if !httpx.DecodeJSON(w, r, &body) {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	s, err := h.svc.CloseSession(r.Context(), p, orgID, sessionID, body.DeclaredAmount, body.Password)
	if err != nil {
		fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, s)
}

func (h *Handler) currentSession(w http.ResponseWriter, r *http.Request) {
	orgID, ok := orgParam(w, r)
	if !ok {
		return
	}
	p, _ := contracts.PrincipalFrom(r.Context())
	s, err := h.svc.CurrentSession(r.Context(), p, orgID)
	if err != nil {
		fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, s)
}
