package store

import (
	"example.com/observatory-log/internal/domain"
	"sort"
	"time"
)

func SortIDs(ids []string) []string {
	result := append([]string(nil), ids...)
	sort.Strings(result)
	return result
}

type Reader interface {
	GetSensor(string) (domain.Sensor, error)
	ListReadings(string, time.Time, time.Time) ([]domain.Reading, error)
}
type Writer interface {
	CreateSensor(domain.Sensor) error
	UpdateSensor(domain.Sensor) error
	AddReading(domain.Reading) error
	AddCalibration(domain.Calibration) error
}

func FilterValid(readings []domain.Reading) []domain.Reading {
	result := make([]domain.Reading, 0, len(readings))
	for _, item := range readings {
		if item.Valid {
			result = append(result, item)
		}
	}
	return result
}
func CountInvalid(readings []domain.Reading) int {
	count := 0
	for _, item := range readings {
		if !item.Valid {
			count++
		}
	}
	return count
}
func LatestReading(readings []domain.Reading) (domain.Reading, bool) {
	if len(readings) == 0 {
		return domain.Reading{}, false
	}
	latest := readings[0]
	for _, item := range readings[1:] {
		if item.ObservedAt.After(latest.ObservedAt) {
			latest = item
		}
	}
	return latest, true
}
