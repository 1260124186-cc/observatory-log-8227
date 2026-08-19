package service

import (
	"example.com/observatory-log/internal/analysis"
	"example.com/observatory-log/internal/domain"
	"time"
)

func (s *SensorService) Summary(sensorID string, since, until time.Time) (domain.HealthSummary, error) {
	sensor, err := s.store.GetSensor(domain.NormalizeID(sensorID))
	if err != nil {
		return domain.HealthSummary{}, err
	}
	readings, err := s.store.ListReadings(sensor.ID, since, until)
	if err != nil {
		return domain.HealthSummary{}, err
	}
	return domain.BuildSummary(sensor, readings, s.clock()), nil
}
func (s *SensorService) SummaryHours(sensorID string, hours int) (domain.HealthSummary, error) {
	if hours <= 0 {
		hours = 24
	}
	now := s.clock()
	return s.Summary(sensorID, now.Add(-time.Duration(hours)*time.Hour), now)
}
func (s *SensorService) Compare(sensorID string, first, second time.Duration) (float64, error) {
	now := s.clock()
	a, err := s.Summary(sensorID, now.Add(-first), now)
	if err != nil {
		return 0, err
	}
	b, err := s.Summary(sensorID, now.Add(-second), now.Add(-first))
	if err != nil {
		return 0, err
	}
	return a.Mean - b.Mean, nil
}
func (s *SensorService) HealthLabel(summary domain.HealthSummary) string {
	if summary.Readings == 0 {
		return "no-data"
	}
	if summary.OutOfRange > 0 {
		return "attention"
	}
	if summary.CalibrationAgeHours > 720 {
		return "calibration-due"
	}
	return "healthy"
}

func (s *SensorService) DetailedHealth(sensorID string, since, until time.Time) (map[string]any, error) {
	summary, err := s.Summary(sensorID, since, until)
	if err != nil {
		return nil, err
	}
	readings, err := s.Readings(sensorID, since, until)
	if err != nil {
		return nil, err
	}
	values := make([]float64, 0, len(readings))
	for _, reading := range readings {
		if reading.Valid {
			values = append(values, reading.Value)
		}
	}
	stats := analysis.Compute(values)
	return map[string]any{"summary": summary, "statistics": stats, "quality": analysis.Classify(len(readings), summary.OutOfRange, stats.Max-stats.Min)}, nil
}

func ValidReadingValues(readings []domain.Reading) []float64 {
	values := make([]float64, 0, len(readings))
	for _, reading := range readings {
		if reading.Valid {
			values = append(values, reading.Value)
		}
	}
	return values
}
