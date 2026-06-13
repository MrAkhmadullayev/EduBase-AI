package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"edubase-ai/internal/domain"
)

type errorBody struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "internal server error"

	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, domain.ErrUnauthorized):
		status = http.StatusUnauthorized
		message = "unauthorized"
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
		message = "forbidden"
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		message = "not found"
	case errors.Is(err, domain.ErrConflict):
		status = http.StatusConflict
		message = "resource already exists"
	case errors.Is(err, domain.ErrConfigMissing):
		status = http.StatusBadRequest
		message = "AI configuration is incomplete"
	case strings.Contains(err.Error(), "cipher:") || strings.Contains(err.Error(), "message authentication failed"):
		status = http.StatusInternalServerError
		message = "AI configuration decryption failed: The CONFIG_ENCRYPTION_KEY does not match the key used to encrypt the settings in the database. Please log in as Admin and re-save the AI Settings at /admin to re-encrypt them with the current key."
	}

	writeJSON(w, status, errorBody{Error: message})
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}
