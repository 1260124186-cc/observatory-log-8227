package service

import (
	"errors"
	"example.com/observatory-log/internal/domain"
	"example.com/observatory-log/internal/store"
	"testing"
)

func TestRetiredSensorRejectsCalibration(t *testing.T) {
	services := NewServices(store.NewMemory())
	if _, err := services.Sensors.Register("retired", "retired", "north", domain.KindTemperature); err != nil {
		t.Fatal(err)
	}
	if _, err := services.Sensors.Retire("retired"); err != nil {
		t.Fatal(err)
	}
	if _, err := services.Sensors.Calibrate("retired", "ops", 1, 1, services.Sensors.clock()); !errors.Is(err, domain.ErrSensorUnavailable) {
		t.Fatalf("calibration error=%v", err)
	}
}
