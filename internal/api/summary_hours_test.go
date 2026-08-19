package api

import (
	"example.com/observatory-log/internal/domain"
	"example.com/observatory-log/internal/service"
	"example.com/observatory-log/internal/store"
	"example.com/observatory-log/internal/telemetry"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSummaryHoursQueryUsesRequestedWindow(t *testing.T) {
	memory := store.NewMemory()
	services := service.NewServices(memory)
	server := NewServer(services, &telemetry.Counters{})
	if _, err := services.Sensors.Register("s-hours", "hours", "north", domain.KindTemperature); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if _, err := services.Sensors.AddReading("s-hours", 10, "C", now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := services.Sensors.AddReading("s-hours", 12, "C", now.Add(-30*time.Minute)); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/sensors/s-hours/summary?hours=1", strings.NewReader(""))
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, req)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"readings":1`) {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}
