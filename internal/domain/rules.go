package domain

import "math"

type Range struct {
	Min, Max float64
	Unit     string
}

func RangeFor(kind SensorKind) (Range, bool) {
	switch kind {
	case KindTemperature:
		return Range{-80, 80, "C"}, true
	case KindHumidity:
		return Range{0, 100, "%"}, true
	case KindPressure:
		return Range{300, 1200, "hPa"}, true
	default:
		return Range{}, false
	}
}

func ValidateSensorKind(kind SensorKind) error {
	if _, ok := RangeFor(kind); !ok {
		return ErrInvalidInput
	}
	return nil
}
func ValidateReading(kind SensorKind, value float64, unit string) error {
	rangeSpec, ok := RangeFor(kind)
	if !ok || unit != rangeSpec.Unit || math.IsNaN(value) || math.IsInf(value, 0) || value < rangeSpec.Min || value > rangeSpec.Max {
		return ErrInvalidReading
	}
	return nil
}
func ValidateCalibration(offset, scale float64) error {
	if math.IsNaN(offset) || math.IsInf(offset, 0) || math.IsNaN(scale) || math.IsInf(scale, 0) || scale <= 0 || scale > 10 {
		return ErrInvalidCalibration
	}
	return nil
}

func ValidateAll(kind SensorKind, values []float64, unit string) error {
	for _, value := range values {
		if err := ValidateReading(kind, value, unit); err != nil {
			return err
		}
	}
	return nil
}
