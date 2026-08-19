package service

import (
	"example.com/observatory-log/internal/domain"
	"example.com/observatory-log/internal/store"
	"testing"
	"time"
)

func TestPausedSensorCanBeActivatedForReadings(t *testing.T) {
	services := NewServices(store.NewMemory())
	if _, err := services.Sensors.Register("status-1", "Ridge", "north", domain.KindTemperature); err != nil {
		t.Fatal(err)
	}
	if _, err := services.Sensors.Pause("status-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := services.Sensors.Activate("status-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := services.Sensors.AddReading("status-1", 15, "C", time.Time{}); err != nil {
		t.Fatalf("activated sensor rejected reading: %v", err)
	}
}

func TestRetiredSensorCannotBeActivated(t *testing.T) {
	services := NewServices(store.NewMemory())
	if _, err := services.Sensors.Register("status-2", "Ridge", "north", domain.KindTemperature); err != nil {
		t.Fatal(err)
	}
	if _, err := services.Sensors.Retire("status-2"); err != nil {
		t.Fatal(err)
	}
	if _, err := services.Sensors.Activate("status-2"); err != domain.ErrSensorUnavailable {
		t.Fatalf("retired sensor should not be recoverable, got err=%v", err)
	}
	if _, err := services.Sensors.AddReading("status-2", 15, "C", time.Time{}); err == nil {
		t.Fatal("retired sensor accepted reading after activate attempt")
	}
}
