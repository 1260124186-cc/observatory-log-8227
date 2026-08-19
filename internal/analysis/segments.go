package analysis

import "time"

type Segment struct {
	Start, End time.Time
	Points     []Point
	Stats      Statistics
}

func SegmentByGap(points []Point, gap time.Duration) []Segment {
	if len(points) == 0 {
		return nil
	}
	ordered := Sort(points)
	if gap <= 0 {
		gap = time.Hour
	}
	segments := make([]Segment, 0)
	current := Segment{Start: ordered[0].At, Points: []Point{ordered[0]}}
	for _, point := range ordered[1:] {
		if point.At.Sub(current.Points[len(current.Points)-1].At) > gap {
			current.End = current.Points[len(current.Points)-1].At
			current.Stats = Compute(pointValues(current.Points))
			segments = append(segments, current)
			current = Segment{Start: point.At, Points: []Point{point}}
			continue
		}
		current.Points = append(current.Points, point)
	}
	current.End = current.Points[len(current.Points)-1].At
	current.Stats = Compute(pointValues(current.Points))
	return append(segments, current)
}

func NormalizeGap(gap time.Duration) time.Duration {
	if gap <= 0 {
		return time.Hour
	}
	return gap
}
func Longest(segments []Segment) (Segment, bool) {
	if len(segments) == 0 {
		return Segment{}, false
	}
	best := segments[0]
	for _, segment := range segments[1:] {
		if segment.End.Sub(segment.Start) > best.End.Sub(best.Start) {
			best = segment
		}
	}
	return best, true
}
func TotalPoints(segments []Segment) int {
	total := 0
	for _, segment := range segments {
		total += len(segment.Points)
	}
	return total
}
func Flatten(segments []Segment) []Point {
	result := make([]Point, 0, TotalPoints(segments))
	for _, segment := range segments {
		result = append(result, segment.Points...)
	}
	return result
}
