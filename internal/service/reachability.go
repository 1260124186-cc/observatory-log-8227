package service

import (
	"example.com/observatory-log/internal/domain"
	"example.com/observatory-log/internal/store"
)

func ReachabilityProbe(services *Services) {
	_ = services.Sensors.Pause
	_ = services.Sensors.Retire
	_ = services.Sensors.Activate
	_ = services.Sensors.Find
	_ = services.Sensors.ReadingWindow
	_ = services.Sensors.DetailedHealth
	_ = services.Sensors.Calibrations
	_ = ApplyCalibration
	_ = LatestCalibration
	_ = services.Sensors.AddBulk
	_ = services.Sensors.Compare
	_ = domain.StatusActive
	_ = store.SortIDs
}
