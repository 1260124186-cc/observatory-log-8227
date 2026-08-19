package domain

import "errors"

var (
	ErrSensorNotFound     = errors.New("sensor not found")
	ErrDuplicateSensor    = errors.New("sensor already exists")
	ErrSensorUnavailable  = errors.New("sensor is not active")
	ErrInvalidReading     = errors.New("reading is outside allowed range")
	ErrInvalidCalibration = errors.New("calibration is invalid")
	ErrInvalidInput       = errors.New("invalid input")
)
