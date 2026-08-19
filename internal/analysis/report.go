package analysis

import (
	"example.com/observatory-log/internal/domain"
	"fmt"
	"time"
)

type Report struct {
	Title       string
	GeneratedAt time.Time
	Stats       Statistics
	Trend       Trend
	Quality     Quality
	Risk        Risk
	Narrative   string
}

func BuildReport(title string, points []Point, low, high float64, now time.Time) Report {
	values := pointValues(points)
	stats := Compute(values)
	trend := Linear(points)
	quality := Classify(len(points), len(DetectBounds(values, low, high)), stats.Max-stats.Min)
	risk := Assess(values, low, high)
	return Report{Title: title, GeneratedAt: now, Stats: stats, Trend: trend, Quality: quality, Risk: risk, Narrative: fmt.Sprintf("%s: %s; %s; risk=%s", title, FormatStatistics(stats), SummaryLine(trend, quality), risk.Level)}
}
func (r Report) IsActionable() bool {
	return r.Quality == QualityWatch || r.Quality == QualityPoor || RiskRequiresReview(r.Risk)
}
func (r Report) Age(now time.Time) time.Duration { return now.Sub(r.GeneratedAt) }
func (r Report) Short() string                   { return r.Narrative }
func (r Report) Score() float64                  { return Score(r.Stats.Count, 0, 0, r.Stats.Max-r.Stats.Min) }
func CalibratedReport(report Report, calibration domain.Calibration) Report {
	report.Stats.Mean = calibration.Effective(report.Stats.Mean)
	return report
}
func MergeReports(first, second Report) Report {
	values := []float64{first.Stats.Mean, second.Stats.Mean}
	return Report{Title: first.Title + " + " + second.Title, GeneratedAt: first.GeneratedAt, Stats: Compute(values), Quality: Classify(2, 0, Range(values)), Risk: CombineRisk(first.Risk, second.Risk), Narrative: first.Narrative + " | " + second.Narrative}
}
