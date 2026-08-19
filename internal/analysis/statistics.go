package analysis

import "math"

type Statistics struct {
	Count             int
	Sum               float64
	Mean              float64
	Min               float64
	Max               float64
	Variance          float64
	StandardDeviation float64
}

func Compute(values []float64) Statistics {
	result := Statistics{Count: len(values)}
	if len(values) == 0 {
		return result
	}
	result.Min = values[0]
	result.Max = values[0]
	for _, value := range values {
		result.Sum += value
		if value < result.Min {
			result.Min = value
		}
		if value > result.Max {
			result.Max = value
		}
	}
	result.Mean = result.Sum / float64(result.Count)
	for _, value := range values {
		delta := value - result.Mean
		result.Variance += delta * delta
	}
	result.Variance /= float64(result.Count)
	result.StandardDeviation = math.Sqrt(result.Variance)
	return result
}
func Median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	copyValues := append([]float64(nil), values...)
	for i := 0; i < len(copyValues); i++ {
		for j := i + 1; j < len(copyValues); j++ {
			if copyValues[j] < copyValues[i] {
				copyValues[i], copyValues[j] = copyValues[j], copyValues[i]
			}
		}
	}
	middle := len(copyValues) / 2
	if len(copyValues)%2 == 1 {
		return copyValues[middle]
	}
	return (copyValues[middle-1] + copyValues[middle]) / 2
}
func Percentile(values []float64, percent float64) float64 {
	if len(values) == 0 {
		return 0
	}
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	copyValues := append([]float64(nil), values...)
	for i := 0; i < len(copyValues); i++ {
		for j := i + 1; j < len(copyValues); j++ {
			if copyValues[j] < copyValues[i] {
				copyValues[i], copyValues[j] = copyValues[j], copyValues[i]
			}
		}
	}
	position := percent / 100 * float64(len(copyValues)-1)
	lower := int(position)
	upper := lower + 1
	if upper >= len(copyValues) {
		return copyValues[lower]
	}
	fraction := position - float64(lower)
	return copyValues[lower] + (copyValues[upper]-copyValues[lower])*fraction
}
func Sum(values []float64) float64 {
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total
}
func Mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	return Sum(values) / float64(len(values))
}
func Min(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	value := values[0]
	for _, candidate := range values[1:] {
		if candidate < value {
			value = candidate
		}
	}
	return value
}
func Max(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	value := values[0]
	for _, candidate := range values[1:] {
		if candidate > value {
			value = candidate
		}
	}
	return value
}
func Range(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	return Max(values) - Min(values)
}
func Clamp(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}
func IsFinite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }

func MeanFinite(values []float64) float64 {
	filtered := make([]float64, 0, len(values))
	for _, value := range values {
		if IsFinite(value) {
			filtered = append(filtered, value)
		}
	}
	return Mean(filtered)
}
