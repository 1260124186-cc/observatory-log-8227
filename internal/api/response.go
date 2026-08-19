package api

import (
	"encoding/json"
	"errors"
	"example.com/observatory-log/internal/domain"
	"example.com/observatory-log/internal/validation"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeText(w http.ResponseWriter, status int, value string) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(value))
}
func writeError(w http.ResponseWriter, status int, message string) {
	validation.WriteError(w, status, message)
}
func statusForError(err error) int {
	switch {
	case errors.Is(err, domain.ErrSensorNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrDuplicateSensor), errors.Is(err, domain.ErrInvalidInput), errors.Is(err, domain.ErrInvalidReading), errors.Is(err, domain.ErrInvalidCalibration):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrSensorUnavailable):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
