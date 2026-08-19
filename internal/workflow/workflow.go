package workflow

import (
	"example.com/observatory-log/internal/domain"
	"example.com/observatory-log/internal/service"
	"time"
)

type Coordinator struct{ services *service.Services }

func NewCoordinator(services *service.Services) *Coordinator { return &Coordinator{services: services} }
func (c *Coordinator) RegisterAndRead(id string, kind domain.SensorKind, value float64, unit string) (domain.Reading, error) {
	if _, err := c.services.Sensors.Register(id, id, "field", kind); err != nil {
		return domain.Reading{}, err
	}
	return c.services.Sensors.AddReading(id, value, unit, time.Now())
}
func (c *Coordinator) CalibrateAndSummarize(id, operator string, offset, scale float64) (domain.HealthSummary, error) {
	if _, err := c.services.Sensors.Calibrate(id, operator, offset, scale, time.Now()); err != nil {
		return domain.HealthSummary{}, err
	}
	return c.services.Sensors.SummaryHours(id, 24)
}
func (c *Coordinator) IngestBatch(id, unit string, values []float64) (int, error) {
	items, err := c.services.Sensors.AddBulk(id, values, unit)
	return len(items), err
}

func ReachabilityProbe(coordinator *Coordinator) {
	_ = coordinator.RegisterAndRead
	_ = coordinator.CalibrateAndSummarize
	_ = coordinator.IngestBatch
}

func (c *Coordinator) Resume(id string) (domain.Sensor, error) {
	return c.services.Sensors.Activate(id)
}
