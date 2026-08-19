package service

import (
	"example.com/observatory-log/internal/domain"
	"example.com/observatory-log/internal/store"
	"testing"
	"time"
)

func TestBulkReadingsRollbackOnInvalidValue(t *testing.T) {
	services := NewServices(store.NewMemory())
	if _, err := services.Sensors.Register("bulk-1", "Ridge", "north", domain.KindTemperature); err != nil {
		t.Fatal(err)
	}
	if _, err := services.Sensors.AddBulk("bulk-1", []float64{10, 999, 12}, "C"); err == nil {
		t.Fatal("expected invalid reading error")
	}
	items, err := services.Sensors.Readings("bulk-1", time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("partial bulk write remained: %d", len(items))
	}
}
