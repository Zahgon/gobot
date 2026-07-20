package aio

type actuatorOptionApplier interface {
	apply(cfg *actuatorConfiguration)
}

type actuatorConfiguration struct {
	scale func(input float64) (value int)
}

type actuatorScaleOption struct {
	scaler func(input float64) (value int)
}

type AnalogActuatorDriver struct {
	*driver

	pin          string
	actuatorCfg  *actuatorConfiguration
	lastValue    float64
	lastRawValue int
}

func NewAnalogActuatorDriver(a AnalogWriter, pin string, opts ...interface{}) *AnalogActuatorDriver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

func WithActuatorScaler(scaler func(input float64) (value int)) actuatorOptionApplier {
	_ = "STUB: not implemented"
	return *new(actuatorOptionApplier)
}

func (a *AnalogActuatorDriver) SetScaler(scaler func(float64) int) {
	_ = "STUB: not implemented"
	return
}

func (a *AnalogActuatorDriver) Pin() string { _ = "STUB: not implemented"; return "" }

func (a *AnalogActuatorDriver) Write(val float64) error { _ = "STUB: not implemented"; return nil }

func (a *AnalogActuatorDriver) RawWrite(val int) error { _ = "STUB: not implemented"; return nil }

func (a *AnalogActuatorDriver) WriteRaw(val int) error { _ = "STUB: not implemented"; return nil }

func (a *AnalogActuatorDriver) Value() float64 { _ = "STUB: not implemented"; return 0 }

func (a *AnalogActuatorDriver) RawValue() int { _ = "STUB: not implemented"; return 0 }

func (o actuatorScaleOption) String() string { _ = "STUB: not implemented"; return "" }

func (o actuatorScaleOption) apply(cfg *actuatorConfiguration) { _ = "STUB: not implemented"; return }

func AnalogActuatorLinearScaler(fromMin, fromMax float64, toMin, toMax int) func(input float64) (value int) {
	_ = "STUB: not implemented"
	return nil
}
