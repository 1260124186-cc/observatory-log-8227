package api

import (
	"example.com/observatory-log/internal/validation"
	"net/http"
	"time"
)

type readingRequest struct {
	SensorID   string    `json:"sensor_id"`
	Value      float64   `json:"value"`
	Unit       string    `json:"unit"`
	ObservedAt time.Time `json:"observed_at"`
}

func (s *Server) createReading(w http.ResponseWriter, r *http.Request) {
	var input readingRequest
	if err := validation.JSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	reading, err := s.services.Sensors.AddReading(input.SensorID, input.Value, input.Unit, input.ObservedAt)
	if err != nil {
		s.counters.Error()
		writeError(w, statusForError(err), err.Error())
		return
	}
	s.counters.Reading()
	writeJSON(w, http.StatusCreated, reading)
}

func bulkStatus(count int) string {
	if count == 0 {
		return "empty"
	}
	return "accepted"
}
