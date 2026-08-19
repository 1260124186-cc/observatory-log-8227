package service

import (
	"errors"
	"example.com/observatory-log/internal/domain"
	"example.com/observatory-log/internal/store"
	"testing"
	"time"
)

func TestSensorReadingAndSummary(t *testing.T) {
	memory := store.NewMemory()
	services := NewServices(memory)
	sensor, err := services.Sensors.Register("s-1", "Ridge", "north", domain.KindTemperature)
	if err != nil {
		t.Fatal(err)
	}
	if sensor.Status != domain.StatusActive {
		t.Fatalf("status=%s", sensor.Status)
	}
	if _, err = services.Sensors.AddReading("s-1", 12, "C", time.Time{}); err != nil {
		t.Fatal(err)
	}
	summary, err := services.Sensors.SummaryHours("s-1", 24)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Readings != 1 || summary.Mean != 12 {
		t.Fatalf("summary=%+v", summary)
	}
}
func TestInvalidAndPausedReadings(t *testing.T) {
	memory := store.NewMemory()
	services := NewServices(memory)
	_, err := services.Sensors.Register("s-2", "Ridge", "north", domain.KindHumidity)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = services.Sensors.AddReading("s-2", 120, "%", time.Time{}); !errors.Is(err, domain.ErrInvalidReading) {
		t.Fatalf("err=%v", err)
	}
	if _, err = services.Sensors.Pause("s-2"); err != nil {
		t.Fatal(err)
	}
	if _, err = services.Sensors.AddReading("s-2", 50, "%", time.Time{}); !errors.Is(err, domain.ErrSensorUnavailable) {
		t.Fatalf("err=%v", err)
	}
}
func TestCalibrationUpdatesSensor(t *testing.T) {
	memory := store.NewMemory()
	services := NewServices(memory)
	_, err := services.Sensors.Register("s-3", "Ridge", "north", domain.KindPressure)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Now().Add(-time.Hour)
	if _, err = services.Sensors.Calibrate("s-3", "engineer", .2, 1, at); err != nil {
		t.Fatal(err)
	}
	sensor, err := services.Sensors.Find("s-3")
	if err != nil {
		t.Fatal(err)
	}
	if !sensor.LastCalibration.Equal(at) {
		t.Fatalf("last=%v", sensor.LastCalibration)
	}
}
