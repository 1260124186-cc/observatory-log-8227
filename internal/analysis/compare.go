package analysis

type Comparison struct {
	Difference float64
	Relative   float64
	Improved   bool
	Direction  string
}

func Compare(previous, current Statistics) Comparison {
	difference := current.Mean - previous.Mean
	relative := 0.0
	if previous.Mean != 0 {
		relative = difference / previous.Mean
	}
	direction := "unchanged"
	if difference > 0 {
		direction = "higher"
	}
	if difference < 0 {
		direction = "lower"
	}
	return Comparison{Difference: difference, Relative: relative, Improved: current.StandardDeviation < previous.StandardDeviation, Direction: direction}
}
func CompareValues(previous, current []float64) Comparison {
	return Compare(Compute(previous), Compute(current))
}
func Delta(first, second []float64) []float64 {
	length := len(first)
	if len(second) < length {
		length = len(second)
	}
	result := make([]float64, length)
	for index := 0; index < length; index++ {
		result[index] = second[index] - first[index]
	}
	return result
}
func Similar(first, second []float64, tolerance float64) bool {
	if len(first) != len(second) {
		return false
	}
	for index := range first {
		difference := first[index] - second[index]
		if difference < -tolerance || difference > tolerance {
			return false
		}
	}
	return true
}
func Correlation(first, second []float64) float64 {
	if len(first) != len(second) || len(first) < 2 {
		return 0
	}
	a := Compute(first)
	b := Compute(second)
	if a.StandardDeviation == 0 || b.StandardDeviation == 0 {
		return 0
	}
	total := 0.0
	for index := range first {
		total += (first[index] - a.Mean) * (second[index] - b.Mean)
	}
	return total / float64(len(first)) / a.StandardDeviation / b.StandardDeviation
}
func Agreement(first, second []float64) string {
	correlation := Correlation(first, second)
	if correlation > .9 {
		return "strong"
	}
	if correlation > .6 {
		return "moderate"
	}
	return "weak"
}
