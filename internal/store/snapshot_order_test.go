package store

import (
	"encoding/json"
	"example.com/observatory-log/internal/domain"
	"testing"
)

func TestExportUsesStableSensorOrder(t *testing.T) {
	memory := NewMemory()
	for _, id := range []string{"sensor-z", "sensor-a", "sensor-m"} {
		if err := memory.CreateSensor(domain.Sensor{ID: id, Label: id, Location: "field", Kind: domain.KindTemperature, Status: domain.StatusActive}); err != nil {
			t.Fatal(err)
		}
	}
	first, _ := json.Marshal(memory.Export())
	for i := 0; i < 20; i++ {
		current, _ := json.Marshal(memory.Export())
		if string(current) != string(first) {
			t.Fatalf("snapshot order changed: first=%s current=%s", first, current)
		}
	}
}
