package analysis

type Thresholds struct {
	Low         float64
	High        float64
	WarningLow  float64
	WarningHigh float64
}

func NewThresholds(low, high float64) Thresholds {
	span := high - low
	return Thresholds{Low: low, High: high, WarningLow: low + span*.05, WarningHigh: high - span*.05}
}
func (t Thresholds) Contains(value float64) bool { return value >= t.Low && value <= t.High }
func (t Thresholds) Warning(value float64) bool  { return value < t.WarningLow || value > t.WarningHigh }
func (t Thresholds) Normalize(value float64) float64 {
	if value < t.Low {
		return t.Low
	}
	if value > t.High {
		return t.High
	}
	return value
}
func (t Thresholds) Distance(value float64) float64 {
	if value < t.Low {
		return t.Low - value
	}
	if value > t.High {
		return value - t.High
	}
	return 0
}
func MergeThresholds(first, second Thresholds) Thresholds {
	low := first.Low
	if second.Low > low {
		low = second.Low
	}
	high := first.High
	if second.High < high {
		high = second.High
	}
	return NewThresholds(low, high)
}
