package api

import (
	"example.com/observatory-log/internal/service"
	"example.com/observatory-log/internal/telemetry"
	"net/http"
	"strings"
	"time"
)

type Server struct {
	services *service.Services
	counters *telemetry.Counters
	started  time.Time
}

func NewServer(services *service.Services, counters *telemetry.Counters) *Server {
	return &Server{services: services, counters: counters, started: time.Now()}
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/metrics", s.metrics)
	mux.HandleFunc("/sensors", s.sensors)
	mux.HandleFunc("/readings", s.readings)
	mux.HandleFunc("/calibrations", s.calibrations)
	mux.HandleFunc("/sensors/", s.sensorByID)
	return s.withHeaders(s.withMetrics(mux))
}
func (s *Server) withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Observatory-Version", "1")
		next.ServeHTTP(w, r)
	})
}
func (s *Server) withMetrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { s.counters.Request(); next.ServeHTTP(w, r) })
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	writeText(w, http.StatusOK, "ok")
}
func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"uptime_seconds": time.Since(s.started).Seconds(), "counters": s.counters.Snapshot()})
}
func (s *Server) sensors(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		s.createSensor(w, r)
		return
	}
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}
func (s *Server) readings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		s.createReading(w, r)
		return
	}
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}
func (s *Server) calibrations(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		s.createCalibration(w, r)
		return
	}
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}
func (s *Server) sensorByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[0] != "sensors" {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}
	if parts[2] == "summary" && r.Method == http.MethodGet {
		s.summary(w, r, parts[1])
		return
	}
	writeError(w, http.StatusNotFound, "route not found")
}
