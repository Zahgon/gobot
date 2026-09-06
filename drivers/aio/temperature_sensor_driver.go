package aio

const kelvinOffset = 273.15

type TemperatureSensorNtcConf struct {
	TC0 int
	R0  float64
	B   float64
	TC1 int
	R1  float64
	t0  float64
	r   float64
}

type TemperatureSensorDriver struct {
	*AnalogSensorDriver
}

func NewTemperatureSensorDriver(a AnalogReader, pin string, opts ...interface{}) *TemperatureSensorDriver {
	_ = "STUB: not implemented"
	return nil
}

func (t *TemperatureSensorDriver) SetNtcScaler(vRef uint, rOhm uint, reverse bool, ntc TemperatureSensorNtcConf) {
	_ = "STUB: not implemented"
	return
}

func (t *TemperatureSensorDriver) SetLinearScaler(fromMin, fromMax int, toMin, toMax float64) {
	_ = "STUB: not implemented"
	return
}

func TemperatureSensorNtcScaler(
	vRef uint,
	rOhm uint,
	reverse bool,
	ntc TemperatureSensorNtcConf,
) func(input int) (value float64) {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // checked before

func temperaturSensorGetResistance(value uint, vRef uint, rSeries uint, reverse bool) float64 {
	_ = "STUB: not implemented"
	return 0
}

func (n *TemperatureSensorNtcConf) getTemp(rntc float64) float64 {
	_ = "STUB: not implemented"
	return 0
}

func (n *TemperatureSensorNtcConf) initialize() { _ = "STUB: not implemented"; return }
