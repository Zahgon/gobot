package aio

import (
	"time"

	"gobot.io/x/gobot/v2"
)

type sensorOptionApplier interface {
	apply(cfg *sensorConfiguration)
}

type sensorConfiguration struct {
	readInterval time.Duration
	scale        func(input int) (value float64)
}

type sensorReadIntervalOption time.Duration

type sensorScaleOption struct {
	scaler func(input int) (value float64)
}

type AnalogSensorDriver struct {
	*driver
	gobot.Eventer

	sensorCfg    *sensorConfiguration
	pin          string
	halt         chan struct{}
	lastRawValue int
	lastValue    float64
	analogRead   func() (int, float64, error)
}

func NewAnalogSensorDriver(a AnalogReader, pin string, opts ...interface{}) *AnalogSensorDriver {
	_ = "STUB: not implemented"
	return nil
}

func WithSensorCyclicRead(interval time.Duration) sensorOptionApplier {
	_ = "STUB: not implemented"
	return *new(sensorOptionApplier)
}

func WithSensorScaler(scaler func(input int) (value float64)) sensorOptionApplier {
	_ = "STUB: not implemented"
	return *new(sensorOptionApplier)
}

func (a *AnalogSensorDriver) SetScaler(scaler func(int) float64) { _ = "STUB: not implemented"; return }

func (a *AnalogSensorDriver) Pin() string { _ = "STUB: not implemented"; return "" }

func (a *AnalogSensorDriver) Read() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func (a *AnalogSensorDriver) ReadRaw() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (a *AnalogSensorDriver) Value() float64 { _ = "STUB: not implemented"; return 0 }

func (a *AnalogSensorDriver) RawValue() int { _ = "STUB: not implemented"; return 0 }

func (a *AnalogSensorDriver) initialize() error { _ = "STUB: not implemented"; return nil }

func (a *AnalogSensorDriver) shutdown() error { _ = "STUB: not implemented"; return nil }

func (a *AnalogSensorDriver) analogSensorRead() (int, float64, error) {
	_ = "STUB: not implemented"
	return 0, 0, nil
}

func (o sensorReadIntervalOption) String() string { _ = "STUB: not implemented"; return "" }

func (o sensorScaleOption) String() string { _ = "STUB: not implemented"; return "" }

func (o sensorReadIntervalOption) apply(cfg *sensorConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o sensorScaleOption) apply(cfg *sensorConfiguration) { _ = "STUB: not implemented"; return }

func AnalogSensorLinearScaler(fromMin, fromMax int, toMin, toMax float64) func(int) float64 {
	_ = "STUB: not implemented"
	return nil
}
