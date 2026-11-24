package handler

import (
	"errors"
	"net/http"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/identity/model"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/httpx"
)

func (h *Handler) respond(w http.ResponseWriter, r *http.Request, status int, v any, err error) {
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, status, v)
}

// fail maps identity's own errors; the shared ones go through httpx.Fail.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, model.ErrInvalidCredentials):
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_credentials")
	case errors.Is(err, model.ErrUnauthenticated):
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated")
	case errors.Is(err, model.ErrDNITaken):
		httpx.WriteError(w, http.StatusConflict, "dni_taken")
	case errors.Is(err, model.ErrCashSessionOpen):
		httpx.WriteError(w, http.StatusConflict, "cash_session_open")
	default:
		httpx.Fail(w, r, err)
	}
}
