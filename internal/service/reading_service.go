package service

import (
	"example.com/observatory-log/internal/domain"
	"time"
)

func (s *SensorService) AddReading(sensorID string, value float64, unit string, observedAt time.Time) (domain.Reading, error) {
	sensor, err := s.store.GetSensor(domain.NormalizeID(sensorID))
	if err != nil {
		return domain.Reading{}, err
	}
	if !sensor.CanRead() {
		return domain.Reading{}, domain.ErrSensorUnavailable
	}
	if observedAt.IsZero() {
		observedAt = s.clock()
	}
	valid := domain.ValidateReading(sensor.Kind, value, unit) == nil
	reading := domain.Reading{ID: domain.NewID("reading"), SensorID: sensor.ID, Value: value, Unit: unit, ObservedAt: observedAt, ReceivedAt: s.clock(), Valid: valid}
	if !valid {
		return reading, domain.ErrInvalidReading
	}
	if err = s.store.AddReading(reading); err != nil {
		return domain.Reading{}, err
	}
	return reading, nil
}
func (s *SensorService) Readings(sensorID string, since, until time.Time) ([]domain.Reading, error) {
	return s.store.ListReadings(domain.NormalizeID(sensorID), since, until)
}
func (s *SensorService) AddBulk(sensorID string, values []float64, unit string) ([]domain.Reading, error) {
	sensor, err := s.store.GetSensor(domain.NormalizeID(sensorID))
	if err != nil {
		return nil, err
	}
	if err := ValidateBulk(values, sensor.Kind, unit); err != nil {
		return nil, err
	}
	result := make([]domain.Reading, 0, len(values))
	for _, value := range values {
		reading, err := s.AddReading(sensorID, value, unit, s.clock())
		if err != nil {
			s.store.RemoveReadings(sensor.ID)
			return result, err
		}
		result = append(result, reading)
	}
	return result, nil
}
func (s *SensorService) ReadingWindow(sensorID string, hours int) ([]domain.Reading, error) {
	if hours <= 0 {
		hours = 24
	}
	now := s.clock()
	return s.Readings(sensorID, now.Add(-time.Duration(hours)*time.Hour), now)
}

func ValidateBulk(values []float64, kind domain.SensorKind, unit string) error {
	for _, value := range values {
		if err := domain.ValidateReading(kind, value, unit); err != nil {
			return err
		}
	}
	return nil
}
