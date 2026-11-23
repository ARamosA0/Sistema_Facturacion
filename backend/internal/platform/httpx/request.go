// Package httpx holds the JSON request/response conventions shared by every
// module's HTTP handlers.
package httpx

import (
	"encoding/json"
	"mime"
	"net/http"
)

const maxBodyBytes = 1 << 20

// DecodeJSON accepts only JSON bodies (blocking simple cross-site form posts)
// and rejects unknown fields, so clients cannot smuggle tenant identifiers.
func DecodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		WriteError(w, http.StatusUnsupportedMediaType, "unsupported_media_type")
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil || dec.More() {
		WriteError(w, http.StatusBadRequest, "invalid_json")
		return false
	}
	return true
}
