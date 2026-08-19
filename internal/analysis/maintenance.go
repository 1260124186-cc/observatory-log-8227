package analysis

import "time"

type Maintenance struct {
	Due         bool
	AgeHours    float64
	Recommended string
	Reasons     []string
}

func MaintenanceStatus(last time.Time, now time.Time, interval time.Duration) Maintenance {
	if last.IsZero() {
		return Maintenance{Due: true, Recommended: "calibration", Reasons: []string{"never-calibrated"}}
	}
	age := now.Sub(last)
	due := age >= interval
	recommendation := "observe"
	if due {
		recommendation = "calibration"
	}
	return Maintenance{Due: due, AgeHours: age.Hours(), Recommended: recommendation, Reasons: maintenanceReasons(age, interval)}
}
func maintenanceReasons(age, interval time.Duration) []string {
	reasons := make([]string, 0)
	if age >= interval {
		reasons = append(reasons, "interval-exceeded")
	}
	if age >= interval/2 {
		reasons = append(reasons, "approaching-due")
	}
	return reasons
}
func NextDue(last time.Time, interval time.Duration) time.Time {
	if last.IsZero() {
		return time.Time{}
	}
	if interval <= 0 {
		interval = 365 * 24 * time.Hour
	}
	return last.Add(interval)
}
func IsDue(last, now time.Time, interval time.Duration) bool {
	return MaintenanceStatus(last, now, interval).Due
}
func MaintenanceLabel(status Maintenance) string {
	if status.Due {
		return "due"
	}
	if len(status.Reasons) > 0 {
		return "soon"
	}
	return "current"
}
func Plan(last time.Time, now time.Time, interval time.Duration) string {
	return MaintenanceLabel(MaintenanceStatus(last, now, interval))
}
