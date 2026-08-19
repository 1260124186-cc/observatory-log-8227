package domain

import "time"

func BuildSummary(sensor Sensor, readings []Reading, now time.Time) HealthSummary {
	summary := HealthSummary{Sensor: sensor}
	for _, reading := range readings {
		summary.Readings++
		if reading.Valid {
			summary.ValidReadings++
		}
		if reading.Value < summary.Minimum || summary.ValidReadings == 1 {
			summary.Minimum = reading.Value
		}
		if reading.Value > summary.Maximum || summary.ValidReadings == 1 {
			summary.Maximum = reading.Value
		}
		if reading.Valid {
			summary.Mean += reading.Value
		}
		if !reading.Valid {
			summary.OutOfRange++
		}
		if reading.ObservedAt.After(summary.LastReading) {
			summary.LastReading = reading.ObservedAt
		}
	}
	if summary.ValidReadings > 0 {
		summary.Mean /= float64(summary.ValidReadings)
	}
	if !sensor.LastCalibration.IsZero() {
		summary.CalibrationAgeHours = now.Sub(sensor.LastCalibration).Hours()
	}
	return summary
}
