package service

import (
	"example.com/observatory-log/internal/domain"
	"example.com/observatory-log/internal/store"
	"strings"
	"time"
)

type SensorService struct {
	store *store.Memory
	clock func() time.Time
}

func NewSensorService(memory *store.Memory) *SensorService {
	return &SensorService{store: memory, clock: time.Now}
}
func (s *SensorService) Register(id, label, location string, kind domain.SensorKind) (domain.Sensor, error) {
	id = domain.NormalizeID(id)
	label = domain.NormalizeLabel(label)
	if id == "" || label == "" || strings.TrimSpace(location) == "" {
		return domain.Sensor{}, domain.ErrInvalidInput
	}
	if err := domain.ValidateSensorKind(kind); err != nil {
		return domain.Sensor{}, err
	}
	sensor := domain.Sensor{ID: id, Label: label, Location: strings.TrimSpace(location), Kind: kind, Status: domain.StatusActive, CreatedAt: s.clock()}
	if err := s.store.CreateSensor(sensor); err != nil {
		return domain.Sensor{}, err
	}
	return sensor, nil
}
func (s *SensorService) Pause(id string) (domain.Sensor, error) {
	return s.changeStatus(id, domain.StatusPaused)
}
func (s *SensorService) Retire(id string) (domain.Sensor, error) {
	return s.changeStatus(id, domain.StatusRetired)
}
func (s *SensorService) Activate(id string) (domain.Sensor, error) {
	// 复用 changeStatus 写回存储：退役设备在守卫中被拒绝，paused 设备恢复后立即可写入读数
	return s.changeStatus(id, domain.StatusActive)
}
func (s *SensorService) changeStatus(id string, status domain.SensorStatus) (domain.Sensor, error) {
	sensor, err := s.store.GetSensor(id)
	if err != nil {
		return domain.Sensor{}, err
	}
	if sensor.IsRetired() && status != domain.StatusRetired {
		return domain.Sensor{}, domain.ErrSensorUnavailable
	}
	sensor.Status = status
	err = s.store.UpdateSensor(sensor)
	return sensor, err
}
func (s *SensorService) Find(id string) (domain.Sensor, error) {
	return s.store.GetSensor(domain.NormalizeID(id))
}
