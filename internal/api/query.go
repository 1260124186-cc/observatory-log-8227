package api

import (
	"net/http"
	"strconv"
	"time"
)

func hoursFromQuery(r *http.Request) int {
	value, err := strconv.Atoi(r.URL.Query().Get("hours"))
	if err != nil || value <= 0 {
		return 24
	}
	if value > 24*365 {
		return 24 * 365
	}
	return value
}
func parseTime(value string) time.Time {
	if value == "" {
		return time.Time{}
	}
	parsed, _ := time.Parse(time.RFC3339, value)
	return parsed
}
