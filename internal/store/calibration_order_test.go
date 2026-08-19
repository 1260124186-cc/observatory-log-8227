package store

import (
	"example.com/observatory-log/internal/domain"
	"testing"
	"time"
)

func TestLateCalibrationDoesNotMakeSensorLookOlder(t *testing.T) {
	memory := NewMemory()
	if err := memory.CreateSensor(domain.Sensor{ID: "cal-order", Kind: domain.KindTemperature, Status: domain.StatusActive}); err != nil {
		t.Fatal(err)
	}
	newer := time.Now().Add(-time.Hour)
	older := newer.Add(-2 * time.Hour)
	if err := memory.AddCalibration(domain.Calibration{ID: "new", SensorID: "cal-order", AppliedAt: newer, Scale: 1}); err != nil {
		t.Fatal(err)
	}
	if err := memory.AddCalibration(domain.Calibration{ID: "old", SensorID: "cal-order", AppliedAt: older, Scale: 1}); err != nil {
		t.Fatal(err)
	}
	sensor, err := memory.GetSensor("cal-order")
	if err != nil {
		t.Fatal(err)
	}
	if !sensor.LastCalibration.Equal(newer) {
		t.Fatalf("latest calibration moved backwards: %v", sensor.LastCalibration)
	}
}
