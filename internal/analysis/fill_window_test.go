package analysis

import (
	"testing"
	"time"
)

func TestFillAlignsPartialWindowToBuckets(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 30, 0, 0, time.UTC)
	end := start.Add(90 * time.Minute)
	points := Fill([]Point{{At: start.Add(30 * time.Minute), Value: 7}}, start, end, time.Hour, 0)
	if len(points) != 3 || points[0].At != start.Truncate(time.Hour) || points[0].Value != 0 || points[1].Value != 7 || points[2].Value != 0 {
		t.Fatalf("filled points=%+v", points)
	}
}
