package analysis

import "strings"

func NormalizeLabel(value string) string {
	return strings.Join(strings.Fields(strings.ToLower(value)), " ")
}
func NormalizeLabels(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		normalized := NormalizeLabel(value)
		if normalized != "" {
			result = append(result, normalized)
		}
	}
	return result
}
func UniqueLabels(values []string) []string {
	result := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range NormalizeLabels(values) {
		if !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}
func HasLabel(values []string, target string) bool {
	target = NormalizeLabel(target)
	for _, value := range values {
		if NormalizeLabel(value) == target {
			return true
		}
	}
	return false
}
func LabelCounts(values []string) map[string]int {
	result := map[string]int{}
	for _, value := range NormalizeLabels(values) {
		result[value]++
	}
	return result
}
func MostCommon(values []string) string {
	counts := LabelCounts(values)
	best := ""
	highest := 0
	for label, count := range counts {
		if count > highest {
			best = label
			highest = count
		}
	}
	return best
}
