package service

import "example.com/observatory-log/internal/store"

type Services struct{ Sensors *SensorService }

func NewServices(memory *store.Memory) *Services { return &Services{Sensors: NewSensorService(memory)} }
