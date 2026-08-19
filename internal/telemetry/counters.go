package telemetry

import "sync/atomic"

type Counters struct {
	Requests     uint64
	Errors       uint64
	Sensors      uint64
	Readings     uint64
	Calibrations uint64
}

func (c *Counters) Request()     { atomic.AddUint64(&c.Requests, 1) }
func (c *Counters) Error()       { atomic.AddUint64(&c.Errors, 1) }
func (c *Counters) Sensor()      { atomic.AddUint64(&c.Sensors, 1) }
func (c *Counters) Reading()     { atomic.AddUint64(&c.Readings, 1) }
func (c *Counters) Calibration() { atomic.AddUint64(&c.Calibrations, 1) }
func (c *Counters) Snapshot() map[string]uint64 {
	return map[string]uint64{"requests": atomic.LoadUint64(&c.Requests), "errors": atomic.LoadUint64(&c.Errors), "sensors": atomic.LoadUint64(&c.Sensors), "readings": atomic.LoadUint64(&c.Readings), "calibrations": atomic.LoadUint64(&c.Calibrations)}
}
