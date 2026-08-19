package domain

import "time"

type SensorStatus string

const (
	StatusActive  SensorStatus = "active"
	StatusPaused  SensorStatus = "paused"
	StatusRetired SensorStatus = "retired"
)

type SensorKind string

const (
	KindTemperature SensorKind = "temperature"
	KindHumidity    SensorKind = "humidity"
	KindPressure    SensorKind = "pressure"
)

type Sensor struct {
	ID, Label, Location        string
	Kind                       SensorKind
	Status                     SensorStatus
	CreatedAt, LastCalibration time.Time
}
type Reading struct {
	ID, SensorID, Unit     string
	Value                  float64
	ObservedAt, ReceivedAt time.Time
	Valid                  bool
}
type Calibration struct {
	ID, SensorID, Operator string
	Offset, Scale          float64
	AppliedAt              time.Time
}
type HealthSummary struct {
	Sensor                 Sensor
	Readings               int
	ValidReadings          int
	Mean, Minimum, Maximum float64
	OutOfRange             int
	LastReading            time.Time
	CalibrationAgeHours    float64
}

func (s Sensor) CanRead() bool                        { return s.Status == StatusActive }
func (s Sensor) IsRetired() bool                      { return s.Status == StatusRetired }
func (r Reading) Age(now time.Time) time.Duration     { return now.Sub(r.ObservedAt) }
func (c Calibration) Effective(value float64) float64 { return value*c.Scale + c.Offset }

func (c Calibration) IsNewerThan(other Calibration) bool { return c.AppliedAt.After(other.AppliedAt) }
