package service

import (
	"example.com/observatory-log/internal/domain"
	"testing"
)

// 校准方向：offset 为正应抬升读数，与 domain.Calibration.Effective 一致。
func TestCalibrationOffsetDirection(t *testing.T) {
	cases := []struct {
		name    string
		value   float64
		cal     domain.Calibration
		want    float64
	}{
		{"positive offset raises", 10, domain.Calibration{Offset: 1, Scale: 1}, 11},
		{"negative offset lowers", 10, domain.Calibration{Offset: -1, Scale: 1}, 9},
		{"scale only multiplies", 10, domain.Calibration{Offset: 0, Scale: 2}, 20},
		{"offset and scale combined", 10, domain.Calibration{Offset: 0.2, Scale: 1.5}, 15.2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ApplyCalibration([]domain.Reading{{Value: c.value, Valid: true}}, c.cal)
			if got[0].Value != c.want {
				t.Fatalf("value=%v cal(offset=%v scale=%v) got=%v want=%v", c.value, c.cal.Offset, c.cal.Scale, got[0].Value, c.want)
			}
		})
	}
}

// 与领域层 Effective 必须保持一致，避免两套公式再次分叉。
func TestApplyCalibrationMatchesEffective(t *testing.T) {
	cal := domain.Calibration{Offset: 0.3, Scale: 1.2}
	for _, v := range []float64{-5, 0, 12.5, 80} {
		applied := ApplyCalibration([]domain.Reading{{Value: v, Valid: true}}, cal)[0].Value
		effective := cal.Effective(v)
		if applied != effective {
			t.Fatalf("value=%v applied=%v effective=%v", v, applied, effective)
		}
	}
}

// 校准只作用于传入读数，不影响其它设备/其它倍率记录。
func TestCalibrationIsolatedPerDevice(t *testing.T) {
	temp := domain.Calibration{Offset: 0.2, Scale: 1}
	hum := domain.Calibration{Offset: 5, Scale: 2}
	tempReading := ApplyCalibration([]domain.Reading{{Value: 12.5, Valid: true}}, temp)[0]
	humReading := ApplyCalibration([]domain.Reading{{Value: 50, Valid: true}}, hum)[0]
	if tempReading.Value != 12.7 {
		t.Fatalf("temp=%v want=12.7", tempReading.Value)
	}
	if humReading.Value != 105 {
		t.Fatalf("humidity=%v want=105", humReading.Value)
	}
}
