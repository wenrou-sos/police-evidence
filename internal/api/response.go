package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"evidence/internal/service"
	"evidence/internal/store"
)

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	return nil
}

func respondError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}
	status := http.StatusInternalServerError
	code := "internal"

	switch {
	case store.IsNotFound(err):
		status = http.StatusNotFound
		code = "not_found"
	case store.IsConflict(err):
		status = http.StatusConflict
		code = "conflict"
	case errors.Is(err, service.ErrInvalidInput):
		status = http.StatusBadRequest
		code = "invalid_input"
	case errors.Is(err, service.ErrInvalidState):
		status = http.StatusConflict
		code = "invalid_state"
	case errors.Is(err, service.ErrInsufficientClearance):
		status = http.StatusForbidden
		code = "insufficient_clearance"
	default:
		status = http.StatusInternalServerError
		code = "internal"
	}

	writeJSON(w, status, errorResponse{
		Error: errorBody{Code: code, Message: err.Error()},
	})
}
