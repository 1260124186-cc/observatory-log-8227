package api

import (
	"example.com/observatory-log/internal/validation"
	"net/http"
	"time"
)

type calibrationRequest struct {
	SensorID  string    `json:"sensor_id"`
	Operator  string    `json:"operator"`
	Offset    float64   `json:"offset"`
	Scale     float64   `json:"scale"`
	AppliedAt time.Time `json:"applied_at"`
}

func (s *Server) createCalibration(w http.ResponseWriter, r *http.Request) {
	var input calibrationRequest
	if err := validation.JSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	calibration, err := s.services.Sensors.Calibrate(input.SensorID, input.Operator, input.Offset, input.Scale, input.AppliedAt)
	if err != nil {
		s.counters.Error()
		writeError(w, statusForError(err), err.Error())
		return
	}
	s.counters.Calibration()
	writeJSON(w, http.StatusCreated, calibration)
}

func calibrationScale(value float64) float64 {
	if value == 0 {
		return 1
	}
	return value
}
