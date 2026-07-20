package aio

type GroveRotaryDriver struct {
	*AnalogSensorDriver
}

func NewGroveRotaryDriver(a AnalogReader, pin string, opts ...interface{}) *GroveRotaryDriver {
	_ = "STUB: not implemented"
	return nil
}

type GroveLightSensorDriver struct {
	*AnalogSensorDriver
}

func NewGroveLightSensorDriver(a AnalogReader, pin string, opts ...interface{}) *GroveLightSensorDriver {
	_ = "STUB: not implemented"
	return nil
}

type GrovePiezoVibrationSensorDriver struct {
	*AnalogSensorDriver
}

func NewGrovePiezoVibrationSensorDriver(
	a AnalogReader,
	pin string,
	opts ...interface{},
) *GrovePiezoVibrationSensorDriver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // no error return value, so there is no better way

type GroveSoundSensorDriver struct {
	*AnalogSensorDriver
}

func NewGroveSoundSensorDriver(a AnalogReader, pin string, opts ...interface{}) *GroveSoundSensorDriver {
	_ = "STUB: not implemented"
	return nil
}
