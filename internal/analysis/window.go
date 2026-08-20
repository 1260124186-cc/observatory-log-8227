package analysis

import (
	"sort"
	"time"
)

type Point struct {
	At    time.Time
	Value float64
}

func Sort(points []Point) []Point {
	result := append([]Point(nil), points...)
	sort.SliceStable(result, func(i, j int) bool { return result[i].At.Before(result[j].At) })
	return result
}
func Between(points []Point, start, end time.Time) []Point {
	result := make([]Point, 0, len(points))
	for _, point := range points {
		if !start.IsZero() && point.At.Before(start) {
			continue
		}
		if !end.IsZero() && point.At.After(end) {
			continue
		}
		result = append(result, point)
	}
	return result
}
func Latest(points []Point) (Point, bool) {
	if len(points) == 0 {
		return Point{}, false
	}
	latest := points[0]
	for _, point := range points[1:] {
		if point.At.After(latest.At) {
			latest = point
		}
	}
	return latest, true
}
func Earliest(points []Point) (Point, bool) {
	if len(points) == 0 {
		return Point{}, false
	}
	earliest := points[0]
	for _, point := range points[1:] {
		if point.At.Before(earliest.At) {
			earliest = point
		}
	}
	return earliest, true
}
func Bucket(points []Point, size time.Duration) map[time.Time][]Point {
	result := map[time.Time][]Point{}
	if size <= 0 {
		size = time.Hour
	}
	for _, point := range points {
		key := point.At.Truncate(size)
		result[key] = append(result[key], point)
	}
	return result
}
func Fill(points []Point, start, end time.Time, size time.Duration, value float64) []Point {
	if size <= 0 {
		size = time.Hour
	}
	known := map[time.Time]float64{}
	for _, point := range points {
		known[point.At.Truncate(size)] = point.Value
	}
	result := make([]Point, 0)
	// 游标对齐到桶起点，确保非整点起止时间的查询仍能承接已有读数
	for cursor := start.Truncate(size); !cursor.After(end); cursor = cursor.Add(size) {
		item := Point{At: cursor, Value: value}
		if existing, ok := known[cursor]; ok {
			item.Value = existing
		}
		result = append(result, item)
	}
	return result
}
func Duration(points []Point) time.Duration {
	if len(points) < 2 {
		return 0
	}
	first, _ := Earliest(points)
	last, _ := Latest(points)
	return last.At.Sub(first.At)
}
