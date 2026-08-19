package analysis

type Quality string

const (
	QualityExcellent Quality = "excellent"
	QualityGood      Quality = "good"
	QualityWatch     Quality = "watch"
	QualityPoor      Quality = "poor"
)

func Classify(count, invalid int, spread float64) Quality {
	if count == 0 {
		return QualityPoor
	}
	ratio := float64(invalid) / float64(count)
	if ratio > 0.2 {
		return QualityPoor
	}
	if ratio > 0.05 {
		return QualityWatch
	}
	if spread > 50 {
		return QualityWatch
	}
	if invalid == 0 && spread < 10 {
		return QualityExcellent
	}
	return QualityGood
}
func Score(count, invalid int, calibrationAge, spread float64) float64 {
	if count == 0 {
		return 0
	}
	score := 100.0
	score -= float64(invalid) * 100 / float64(count)
	if calibrationAge > 720 {
		score -= 20
	} else if calibrationAge > 360 {
		score -= 8
	}
	if spread > 100 {
		score -= 15
	} else if spread > 50 {
		score -= 8
	}
	return Clamp(score, 0, 100)
}
func Label(score float64) string {
	switch {
	case score >= 90:
		return "excellent"
	case score >= 70:
		return "good"
	case score >= 40:
		return "watch"
	default:
		return "poor"
	}
}
func Completeness(expected, actual int) float64 {
	if expected <= 0 {
		return 1
	}
	if actual < 0 {
		return 0
	}
	value := float64(actual) / float64(expected)
	return Clamp(value, 0, 1)
}
func Freshness(ageHours float64) string {
	if ageHours < 24 {
		return "fresh"
	}
	if ageHours < 168 {
		return "aging"
	}
	return "stale"
}
