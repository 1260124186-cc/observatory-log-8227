package domain

import (
	"testing"
	"time"
)

func TestReadingRanges(t *testing.T) {
	if err := ValidateReading(KindTemperature, 20, "C"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateReading(KindTemperature, 81, "C"); err == nil {
		t.Fatal("expected range error")
	}
	if err := ValidateReading(KindHumidity, 50, "C"); err == nil {
		t.Fatal("expected unit error")
	}
}
func TestSummary(t *testing.T) {
	sensor := Sensor{ID: "s", Kind: KindTemperature}
	summary := BuildSummary(sensor, []Reading{{Value: 2, Valid: true}, {Value: 4, Valid: true}, {Value: 99, Valid: false}}, now())
	if summary.Readings != 3 || summary.ValidReadings != 2 || summary.Mean != 3 || summary.OutOfRange != 1 {
		t.Fatalf("summary=%+v", summary)
	}
}
func now() (value time.Time) { return time.Now() }
