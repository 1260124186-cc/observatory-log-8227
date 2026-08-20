package analysis

import "time"

func AverageBuckets(points []Point, size time.Duration) []Point {
	buckets := Bucket(points, size)
	keys := make([]time.Time, 0, len(buckets))
	for key := range buckets {
		keys = append(keys, key)
	}
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j].Before(keys[i]) {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	result := make([]Point, 0, len(keys))
	for _, key := range keys {
		items := buckets[key]
		values := make([]float64, len(items))
		for index, item := range items {
			values[index] = item.Value
		}
		result = append(result, Point{At: key, Value: Mean(values)})
	}
	return result
}
func SumBuckets(points []Point, size time.Duration) []Point {
	buckets := Bucket(points, size)
	result := make([]Point, 0, len(buckets))
	for key, items := range buckets {
		values := make([]float64, len(items))
		for index, item := range items {
			values[index] = item.Value
		}
		result = append(result, Point{At: key, Value: Sum(values)})
	}
	return Sort(result)
}
func Nearest(points []Point, target time.Time) (Point, bool) {
	if len(points) == 0 {
		return Point{}, false
	}
	best := points[0]
	distance := absDuration(best.At.Sub(target))
	for _, point := range points[1:] {
		candidate := absDuration(point.At.Sub(target))
		if candidate < distance {
			best = point
			distance = candidate
		}
	}
	return best, true
}
func absDuration(value time.Duration) time.Duration {
	if value < 0 {
		return -value
	}
	return value
}
func Interpolate(first, second Point, target time.Time) float64 {
	duration := second.At.Sub(first.At)
	if duration == 0 {
		return first.Value
	}
	ratio := float64(target.Sub(first.At)) / float64(duration)
	// 区间外不外推,停在最近的边界实测值,避免给出超出首尾读数的值
	ratio = Clamp(ratio, 0, 1)
	return first.Value + (second.Value-first.Value)*ratio
}
func Resample(points []Point, start, end time.Time, size time.Duration) []Point {
	if size <= 0 {
		size = time.Hour
	}
	ordered := Sort(points)
	result := make([]Point, 0)
	for cursor := start; !cursor.After(end); cursor = cursor.Add(size) {
		if point, ok := Nearest(ordered, cursor); ok && absDuration(point.At.Sub(cursor)) <= size {
			result = append(result, Point{At: cursor, Value: point.Value})
		}
	}
	return result
}
