package analysis

import (
	"fmt"
	"strings"
)

func FormatFloat(value float64) string { return fmt.Sprintf("%.3f", value) }
func FormatStatistics(stats Statistics) string {
	return fmt.Sprintf("count=%d mean=%s min=%s max=%s sd=%s", stats.Count, FormatFloat(stats.Mean), FormatFloat(stats.Min), FormatFloat(stats.Max), FormatFloat(stats.StandardDeviation))
}
func FormatAnomalies(items []Anomaly) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		parts = append(parts, fmt.Sprintf("%d:%s", item.Index, FormatFloat(item.Value)))
	}
	return strings.Join(parts, ",")
}
func JoinLabels(labels []string) string {
	clean := make([]string, 0, len(labels))
	for _, label := range labels {
		if strings.TrimSpace(label) != "" {
			clean = append(clean, strings.TrimSpace(label))
		}
	}
	return strings.Join(clean, " / ")
}
func SummaryLine(trend Trend, quality Quality) string {
	return fmt.Sprintf("trend=%s quality=%s slope=%s", trend.Direction, quality, FormatFloat(trend.Slope))
}
