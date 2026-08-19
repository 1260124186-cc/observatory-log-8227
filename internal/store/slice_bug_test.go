package store

import (
	"example.com/observatory-log/internal/domain"
	"testing"
	"time"
)

func TestReadingQueryDoesNotExposeStoreSlice(t *testing.T) {
	memory := NewMemory()
	if err := memory.CreateSensor(domain.Sensor{ID: "slice", Kind: domain.KindTemperature, Status: domain.StatusActive}); err != nil {
		t.Fatal(err)
	}
	if err := memory.AddReading(domain.Reading{ID: "first", SensorID: "slice", Value: 10, Valid: true, ObservedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	items, err := memory.ListReadings("slice", time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	items[0].Value = 99
	fresh, err := memory.ListReadings("slice", time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if fresh[0].Value != 10 {
		t.Fatalf("query mutated stored reading: %+v", fresh)
	}
}
