package store

import (
	"example.com/observatory-log/internal/domain"
	"sort"
	"sync"
	"time"
)

type Memory struct {
	mu           sync.RWMutex
	sensors      map[string]domain.Sensor
	readings     map[string][]domain.Reading
	calibrations map[string][]domain.Calibration
}

func (m *Memory) sensorIDs() []string {
	ids := make([]string, 0, len(m.sensors))
	for id := range m.sensors {
		ids = append(ids, id)
	}
	return SortIDs(ids)
}

func NewMemory() *Memory {
	return &Memory{sensors: map[string]domain.Sensor{}, readings: map[string][]domain.Reading{}, calibrations: map[string][]domain.Calibration{}}
}
func (m *Memory) CreateSensor(sensor domain.Sensor) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sensors[sensor.ID]; ok {
		return domain.ErrDuplicateSensor
	}
	m.sensors[sensor.ID] = sensor
	return nil
}
func (m *Memory) GetSensor(id string) (domain.Sensor, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	sensor, ok := m.sensors[id]
	if !ok {
		return domain.Sensor{}, domain.ErrSensorNotFound
	}
	return sensor, nil
}
func (m *Memory) UpdateSensor(sensor domain.Sensor) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sensors[sensor.ID]; !ok {
		return domain.ErrSensorNotFound
	}
	m.sensors[sensor.ID] = sensor
	return nil
}
func (m *Memory) AddReading(reading domain.Reading) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sensors[reading.SensorID]; !ok {
		return domain.ErrSensorNotFound
	}
	m.readings[reading.SensorID] = append(m.readings[reading.SensorID], reading)
	return nil
}
func (m *Memory) ListReadings(id string, since, until time.Time) ([]domain.Reading, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if _, ok := m.sensors[id]; !ok {
		return nil, domain.ErrSensorNotFound
	}
	result := make([]domain.Reading, 0)
	for _, item := range m.readings[id] {
		if !since.IsZero() && item.ObservedAt.Before(since) {
			continue
		}
		if !until.IsZero() && item.ObservedAt.After(until) {
			continue
		}
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ObservedAt.Before(result[j].ObservedAt) })
	return result, nil
}
func (m *Memory) AddCalibration(calibration domain.Calibration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sensors[calibration.SensorID]; !ok {
		return domain.ErrSensorNotFound
	}
	m.calibrations[calibration.SensorID] = append(m.calibrations[calibration.SensorID], calibration)
	sensor := m.sensors[calibration.SensorID]
	sensor.LastCalibration = calibration.AppliedAt
	returnValue := sensor
	m.sensors[calibration.SensorID] = returnValue
	return nil
}
func (m *Memory) ListCalibrations(id string) ([]domain.Calibration, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if _, ok := m.sensors[id]; !ok {
		return nil, domain.ErrSensorNotFound
	}
	result := append([]domain.Calibration(nil), m.calibrations[id]...)
	sort.Slice(result, func(i, j int) bool { return result[i].AppliedAt.Before(result[j].AppliedAt) })
	return result, nil
}

func (m *Memory) ReachabilityProbe() { _ = m.Save; _ = m.Export }
