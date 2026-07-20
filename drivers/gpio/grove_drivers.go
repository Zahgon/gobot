package gpio

type GroveRelayDriver struct {
	*RelayDriver
}

func NewGroveRelayDriver(a DigitalWriter, pin string) *GroveRelayDriver {
	_ = "STUB: not implemented"
	return nil
}

type GroveLedDriver struct {
	*LedDriver
}

func NewGroveLedDriver(a DigitalWriter, pin string) *GroveLedDriver {
	_ = "STUB: not implemented"
	return nil
}

type GroveBuzzerDriver struct {
	*BuzzerDriver
}

func NewGroveBuzzerDriver(a DigitalWriter, pin string, opts ...interface{}) *GroveBuzzerDriver {
	_ = "STUB: not implemented"
	return nil
}

type GroveButtonDriver struct {
	*ButtonDriver
}

func NewGroveButtonDriver(a DigitalReader, pin string, opts ...interface{}) *GroveButtonDriver {
	_ = "STUB: not implemented"
	return nil
}

type GroveTouchDriver struct {
	*ButtonDriver
}

func NewGroveTouchDriver(a DigitalReader, pin string, opts ...interface{}) *GroveTouchDriver {
	_ = "STUB: not implemented"
	return nil
}

type GroveMagneticSwitchDriver struct {
	*ButtonDriver
}

func NewGroveMagneticSwitchDriver(a DigitalReader, pin string, opts ...interface{}) *GroveMagneticSwitchDriver {
	_ = "STUB: not implemented"
	return nil
}
