package analysis

import "time"

type Calendar struct {
	Start time.Time
	End   time.Time
	Days  int
	Hours float64
}

func BuildCalendar(start, end time.Time) Calendar {
	if end.Before(start) {
		start, end = end, start
	}
	duration := end.Sub(start)
	return Calendar{Start: start, End: end, Days: int(duration/(24*time.Hour)) + 1, Hours: duration.Hours()}
}
func DaysBetween(start, end time.Time) int      { return BuildCalendar(start, end).Days }
func HoursBetween(start, end time.Time) float64 { return BuildCalendar(start, end).Hours }
func DayStart(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, value.Location())
}
func DayEnd(value time.Time) time.Time { return DayStart(value).Add(24*time.Hour - time.Nanosecond) }
func IsSameDay(first, second time.Time) bool {
	return first.Year() == second.Year() && first.YearDay() == second.YearDay() && first.Location() == second.Location()
}
func WeekStart(value time.Time) time.Time {
	start := DayStart(value)
	offset := (int(start.Weekday()) + 6) % 7
	return start.Add(-time.Duration(offset) * 24 * time.Hour)
}
func MonthStart(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), 1, 0, 0, 0, 0, value.Location())
}
func MonthEnd(value time.Time) time.Time {
	return MonthStart(value).AddDate(0, 1, 0).Add(-time.Nanosecond)
}
func DateRange(start, end time.Time) []time.Time {
	result := make([]time.Time, 0)
	for cursor := DayStart(start); !cursor.After(DayStart(end)); cursor = cursor.Add(24 * time.Hour) {
		result = append(result, cursor)
	}
	return result
}
func SplitByDay(points []Point) map[time.Time][]Point {
	result := map[time.Time][]Point{}
	for _, point := range points {
		key := DayStart(point.At)
		result[key] = append(result[key], point)
	}
	return result
}
func BusinessHours(start, end time.Time) float64 {
	if end.Before(start) {
		return 0
	}
	total := 0.0
	for cursor := start; cursor.Before(end); cursor = cursor.Add(time.Hour) {
		if cursor.Weekday() != time.Saturday && cursor.Weekday() != time.Sunday {
			total++
		}
	}
	return total
}
func Within(value, start, end time.Time) bool { return !value.Before(start) && !value.After(end) }

func BoundTime(value, start, end time.Time) time.Time {
	if end.Before(start) {
		start, end = end, start
	}
	if value.Before(start) {
		return start
	}
	if value.After(end) {
		return end
	}
	return value
}
