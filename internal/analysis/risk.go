package analysis

import "math"

type Risk struct {
	Level   string
	Score   float64
	Reasons []string
}

func Assess(values []float64, low, high float64) Risk {
	if len(values) == 0 {
		return Risk{Level: "unknown"}
	}
	bounds := DetectBounds(values, low, high)
	stats := Compute(values)
	score := 0.0
	if len(bounds) > 0 {
		score += float64(len(bounds)) * 20
	}
	if stats.StandardDeviation > math.Abs(high-low)/4 {
		score += 20
	}
	if score > 100 {
		score = 100
	}
	level := "low"
	if score >= 60 {
		level = "high"
	} else if score >= 25 {
		level = "medium"
	}
	reasons := make([]string, 0)
	if len(bounds) > 0 {
		reasons = append(reasons, "physical-bound")
	}
	if stats.StandardDeviation > math.Abs(high-low)/4 {
		reasons = append(reasons, "high-variance")
	}
	return Risk{Level: level, Score: score, Reasons: reasons}
}
func RiskScore(values []float64, low, high float64) float64 { return Assess(values, low, high).Score }
func RiskLevel(values []float64, low, high float64) string  { return Assess(values, low, high).Level }
func AddReason(risk Risk, reason string) Risk {
	for _, existing := range risk.Reasons {
		if existing == reason {
			return risk
		}
	}
	risk.Reasons = append(risk.Reasons, reason)
	return risk
}
func CombineRisk(first, second Risk) Risk {
	score := first.Score + second.Score
	if score > 100 {
		score = 100
	}
	level := "low"
	if score >= 60 {
		level = "high"
	} else if score >= 25 {
		level = "medium"
	}
	reasons := append(append([]string{}, first.Reasons...), second.Reasons...)
	return Risk{Level: level, Score: score, Reasons: reasons}
}
func RiskRequiresReview(risk Risk) bool { return risk.Level == "high" || risk.Level == "medium" }
