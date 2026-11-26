package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
)

// Respond writes v with status, or the error mapped by Fail.
func Respond(w http.ResponseWriter, r *http.Request, status int, v any, err error) {
	if err != nil {
		Fail(w, r, err)
		return
	}
	WriteJSON(w, status, v)
}

// Fail maps the shared domain errors to HTTP; anything else is a logged 500
// whose details never reach the client.
func Fail(w http.ResponseWriter, r *http.Request, err error) {
	var v contracts.ValidationError
	switch {
	case errors.As(err, &v):
		WriteJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "validation_failed", "field": v.Field})
	case errors.Is(err, contracts.ErrInvalidPassword):
		WriteError(w, http.StatusForbidden, "invalid_password")
	case errors.Is(err, contracts.ErrReauthenticationRequired):
		WriteError(w, http.StatusForbidden, "reauthentication_required")
	case errors.Is(err, contracts.ErrForbidden):
		WriteError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, contracts.ErrNotFound):
		WriteError(w, http.StatusNotFound, "not_found")
	case errors.Is(err, contracts.ErrConflict):
		WriteError(w, http.StatusConflict, "conflict")
	case errors.Is(err, contracts.ErrInsufficientCapacity):
		WriteError(w, http.StatusConflict, "insufficient_capacity")
	case errors.Is(err, contracts.ErrDepartureNotSellable):
		WriteError(w, http.StatusConflict, "departure_not_sellable")
	case errors.Is(err, contracts.ErrPlanLimit):
		WriteError(w, http.StatusConflict, "plan_limit")
	case errors.Is(err, contracts.ErrSubscriptionSuspended):
		WriteError(w, http.StatusPaymentRequired, "subscription_suspended")
	default:
		slog.ErrorContext(r.Context(), "request failed", "error", err, "request_id", middleware.GetReqID(r.Context()))
		WriteError(w, http.StatusInternalServerError, "internal_error")
	}
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func WriteError(w http.ResponseWriter, status int, code string) {
	WriteJSON(w, status, map[string]string{"error": code})
}
