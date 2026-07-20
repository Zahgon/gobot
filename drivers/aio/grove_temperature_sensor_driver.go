package aio

type GroveTemperatureSensorDriver struct {
	*TemperatureSensorDriver
}

func NewGroveTemperatureSensorDriver(a AnalogReader, pin string, opts ...interface{}) *GroveTemperatureSensorDriver {
	_ = "STUB: not implemented"
	return nil
}

func (t *TemperatureSensorDriver) Temperature() float64 { _ = "STUB: not implemented"; return 0 }
