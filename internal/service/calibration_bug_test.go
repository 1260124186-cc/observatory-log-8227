package service

import (
	"example.com/observatory-log/internal/domain"
	"example.com/observatory-log/internal/store"
	"testing"
	"time"
)

func TestCalibrationOffsetRaisesReading(t *testing.T) {
	memory := store.NewMemory()
	services := NewServices(memory)
	if _, err := services.Sensors.Register("cal-1", "Ridge", "north", domain.KindTemperature); err != nil {
		t.Fatal(err)
	}
	reading := domain.Reading{ID: "r", SensorID: "cal-1", Value: 10, Unit: "C", Valid: true, ObservedAt: time.Now()}
	items := ApplyCalibration([]domain.Reading{reading}, domain.Calibration{Offset: 1, Scale: 1})
	if len(items) != 1 || items[0].Value != 11 {
		t.Fatalf("calibration result=%v", items)
	}
}
