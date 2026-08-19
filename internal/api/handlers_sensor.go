package api

import (
	"example.com/observatory-log/internal/domain"
	"example.com/observatory-log/internal/validation"
	"net/http"
)

type sensorRequest struct {
	ID       string            `json:"id"`
	Label    string            `json:"label"`
	Location string            `json:"location"`
	Kind     domain.SensorKind `json:"kind"`
}

func (s *Server) createSensor(w http.ResponseWriter, r *http.Request) {
	var input sensorRequest
	if err := validation.JSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if input.ID == "" {
		writeError(w, http.StatusBadRequest, "sensor id required")
		return
	}
	sensor, err := s.services.Sensors.Register(input.ID, input.Label, input.Location, input.Kind)
	if err != nil {
		s.counters.Error()
		writeError(w, statusForError(err), err.Error())
		return
	}
	s.counters.Sensor()
	writeJSON(w, http.StatusCreated, sensor)
}
func (s *Server) summary(w http.ResponseWriter, r *http.Request, id string) {
	_ = hoursFromQuery(r)
	_ = parseTime(r.URL.Query().Get("since"))
	summary, err := s.services.Sensors.SummaryHours(id, 24)
	if err != nil {
		s.counters.Error()
		writeError(w, statusForError(err), err.Error())
		return
	}
	summaryMap := map[string]any{"sensor": summary.Sensor, "readings": summary.Readings, "valid_readings": summary.ValidReadings, "mean": summary.Mean, "minimum": summary.Minimum, "maximum": summary.Maximum, "out_of_range": summary.OutOfRange, "last_reading": summary.LastReading, "calibration_age_hours": summary.CalibrationAgeHours, "health": s.services.Sensors.HealthLabel(summary)}
	writeJSON(w, http.StatusOK, summaryMap)
}

func sensorStatusLabel(status domain.SensorStatus) string { if status == domain.StatusActive { return "ready" }; if status == domain.StatusPaused { return "paused" }; return "retired" }
