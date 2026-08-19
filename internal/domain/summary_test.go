package domain

import (
	"testing"
	"time"
)

func TestSummaryIgnoresInvalidReadingValues(t *testing.T) {
	sensor := Sensor{ID: "sensor", Kind: KindTemperature}
	summary := BuildSummary(sensor, []Reading{{Value: 12, Valid: true}, {Value: -999, Valid: false}, {Value: 18, Valid: true}}, time.Now())
	if summary.ValidReadings != 2 || summary.Mean != 15 || summary.Minimum != 12 || summary.Maximum != 18 || summary.OutOfRange != 1 {
		t.Fatalf("invalid value contaminated summary: %+v", summary)
	}
}
