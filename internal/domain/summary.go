package domain

import "time"

func BuildSummary(sensor Sensor, readings []Reading, now time.Time) HealthSummary {
	summary := HealthSummary{Sensor: sensor}
	for _, reading := range readings {
		// 读数总数（含异常）用于计数提醒，异常采样不参与均值与极值统计
		summary.Readings++
		if reading.ObservedAt.After(summary.LastReading) {
			summary.LastReading = reading.ObservedAt
		}
		if !reading.Valid {
			summary.OutOfRange++
			continue
		}
		summary.ValidReadings++
		if reading.Value < summary.Minimum || summary.ValidReadings == 1 {
			summary.Minimum = reading.Value
		}
		if reading.Value > summary.Maximum || summary.ValidReadings == 1 {
			summary.Maximum = reading.Value
		}
		summary.Mean += reading.Value
	}
	if summary.ValidReadings > 0 {
		summary.Mean /= float64(summary.ValidReadings)
	}
	if !sensor.LastCalibration.IsZero() {
		summary.CalibrationAgeHours = now.Sub(sensor.LastCalibration).Hours()
	}
	return summary
}
