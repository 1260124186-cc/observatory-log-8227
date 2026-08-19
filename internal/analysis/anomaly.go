package analysis

import "math"

type Anomaly struct {
	Index  int
	Value  float64
	Score  float64
	Reason string
}

func ZScores(values []float64) []float64 {
	result := make([]float64, len(values))
	stats := Compute(values)
	if stats.StandardDeviation == 0 {
		return result
	}
	for index, value := range values {
		result[index] = (value - stats.Mean) / stats.StandardDeviation
	}
	return result
}
func Detect(values []float64, threshold float64) []Anomaly {
	if threshold <= 0 {
		threshold = 3
	}
	scores := ZScores(values)
	result := make([]Anomaly, 0)
	for index, score := range scores {
		if math.Abs(score) >= threshold {
			result = append(result, Anomaly{Index: index, Value: values[index], Score: score, Reason: "z-score threshold"})
		}
	}
	return result
}
func DetectBounds(values []float64, low, high float64) []Anomaly {
	result := make([]Anomaly, 0)
	for index, value := range values {
		if value < low || value > high {
			result = append(result, Anomaly{Index: index, Value: value, Score: 1, Reason: "physical bounds"})
		}
	}
	return result
}
func Robust(values []float64) []Anomaly {
	if len(values) < 4 {
		return nil
	}
	median := Median(values)
	deviations := make([]float64, len(values))
	for index, value := range values {
		deviations[index] = math.Abs(value - median)
	}
	mad := Median(deviations)
	if mad == 0 {
		return nil
	}
	result := make([]Anomaly, 0)
	for index, value := range values {
		score := 0.6745 * (value - median) / mad
		if math.Abs(score) > 3.5 {
			result = append(result, Anomaly{Index: index, Value: value, Score: score, Reason: "median absolute deviation"})
		}
	}
	return result
}
func OutlierCount(values []float64, threshold float64) int { return len(Detect(values, threshold)) }
func HasAnomaly(values []float64) bool                     { return len(Detect(values, 3)) > 0 }
