package service

import (
	"example.com/observatory-log/internal/domain"
	"strings"
	"time"
)

func (s *SensorService) Calibrate(sensorID, operator string, offset, scale float64, appliedAt time.Time) (domain.Calibration, error) {
	sensor, err := s.store.GetSensor(domain.NormalizeID(sensorID))
	if err != nil {
		return domain.Calibration{}, err
	}
	if strings.TrimSpace(operator) == "" || domain.ValidateCalibration(offset, scale) != nil {
		return domain.Calibration{}, domain.ErrInvalidCalibration
	}
	if appliedAt.IsZero() {
		appliedAt = s.clock()
	}
	calibration := domain.Calibration{ID: domain.NewID("calibration"), SensorID: sensor.ID, Operator: strings.TrimSpace(operator), Offset: offset, Scale: scale, AppliedAt: appliedAt}
	if err = s.store.AddCalibration(calibration); err != nil {
		return domain.Calibration{}, err
	}
	return calibration, nil
}
func (s *SensorService) Calibrations(sensorID string) ([]domain.Calibration, error) {
	return s.store.ListCalibrations(domain.NormalizeID(sensorID))
}
// ApplyCalibration 将校准结果应用到读数，公式与 domain.Calibration.Effective 一致：
// 校准值 = 原始值 * 倍率 + 偏移。偏移为正时抬升读数，为负时压低读数。
func ApplyCalibration(readings []domain.Reading, calibration domain.Calibration) []domain.Reading {
	result := make([]domain.Reading, 0, len(readings))
	for _, item := range readings {
		item.Value = item.Value*calibration.Scale + calibration.Offset
		result = append(result, item)
	}
	return result
}
func LatestCalibration(items []domain.Calibration) (domain.Calibration, bool) {
	if len(items) == 0 {
		return domain.Calibration{}, false
	}
	latest := items[len(items)-1]
	for index := len(items) - 2; index >= 0; index-- {
		if items[index].AppliedAt.After(latest.AppliedAt) {
			latest = items[index]
		}
	}
	return latest, true
}
