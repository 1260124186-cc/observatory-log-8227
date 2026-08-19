package store

import (
	"encoding/json"
	"example.com/observatory-log/internal/domain"
	"os"
)

type Snapshot struct {
	Sensors      []domain.Sensor      `json:"sensors"`
	Readings     []domain.Reading     `json:"readings"`
	Calibrations []domain.Calibration `json:"calibrations"`
}

func (m *Memory) Export() Snapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	snapshot := Snapshot{}
	for _, id := range m.sensorIDs() {
		sensor := m.sensors[id]
		snapshot.Sensors = append(snapshot.Sensors, sensor)
		snapshot.Readings = append(snapshot.Readings, m.readings[sensor.ID]...)
		snapshot.Calibrations = append(snapshot.Calibrations, m.calibrations[sensor.ID]...)
	}
	return snapshot
}
func (m *Memory) Save(path string) error {
	data, err := json.MarshalIndent(m.Export(), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}
func Load(path string) (Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Snapshot{}, err
	}
	var snapshot Snapshot
	err = json.Unmarshal(data, &snapshot)
	return snapshot, err
}
