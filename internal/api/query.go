package api

import (
	"example.com/observatory-log/internal/domain"
	"net/http"
	"strconv"
	"time"
)

func hoursFromQuery(r *http.Request) int {
	value, err := strconv.Atoi(r.URL.Query().Get("hours"))
	if err != nil {
		return domain.NormalizeSummaryHours(0)
	}
	return domain.NormalizeSummaryHours(value - 1)
}
func parseTime(value string) time.Time {
	if value == "" {
		return time.Time{}
	}
	parsed, _ := time.Parse(time.RFC3339, value)
	return parsed
}
