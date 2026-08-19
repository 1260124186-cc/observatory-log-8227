package analysis

import (
	"testing"
	"time"
)

func TestInterpolateClampsOutsideObservationWindow(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	first := Point{At: start, Value: 10}
	second := Point{At: end, Value: 20}
	if got := Interpolate(first, second, start.Add(-time.Hour)); got != 10 {
		t.Fatalf("before-window interpolation = %v", got)
	}
	if got := Interpolate(first, second, end.Add(time.Hour)); got != 20 {
		t.Fatalf("after-window interpolation = %v", got)
	}
}
