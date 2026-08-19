package analysis

import "time"

type Trend struct {
	Slope      float64
	Intercept  float64
	Direction  string
	Confidence float64
}

func Linear(points []Point) Trend {
	if len(points) < 2 {
		return Trend{Direction: "flat"}
	}
	first, _ := Earliest(points)
	last, _ := Latest(points)
	duration := last.At.Sub(first.At).Hours()
	if duration == 0 {
		return Trend{Direction: "flat"}
	}
	slope := (last.Value - first.Value) / duration
	direction := "flat"
	if slope > 0.001 {
		direction = "rising"
	}
	if slope < -0.001 {
		direction = "falling"
	}
	return Trend{Slope: slope, Intercept: first.Value, Direction: direction, Confidence: confidence(points)}
}
func confidence(points []Point) float64 {
	if len(points) < 3 {
		return 0.5
	}
	spread := Range(pointValues(points))
	if spread == 0 {
		return 1
	}
	return Clamp(float64(len(points))/20, 0, 1)
}
func pointValues(points []Point) []float64 {
	values := make([]float64, len(points))
	for index, point := range points {
		values[index] = point.Value
	}
	return values
}
func Forecast(trend Trend, at time.Time, origin time.Time) float64 {
	at = BoundTime(at, origin, at)
	return trend.Intercept + trend.Slope*at.Sub(origin).Hours()
}
func Change(points []Point) float64 {
	if len(points) < 2 {
		return 0
	}
	first, _ := Earliest(points)
	last, _ := Latest(points)
	return last.Value - first.Value
}
func Rate(points []Point) float64 {
	if len(points) < 2 {
		return 0
	}
	first, _ := Earliest(points)
	last, _ := Latest(points)
	hours := last.At.Sub(first.At).Hours()
	if hours == 0 {
		return 0
	}
	return Change(points) / hours
}
