package gpio

type motorOptionApplier interface {
	apply(cfg *motorConfiguration)
}

type motorConfiguration struct {
	modeIsAnalog bool
	directionPin string
	forwardPin   string
	backwardPin  string
}

type motorModeIsAnalogOption bool

type motorDirectionPinOption string

type motorForwardPinOption string

type motorBackwardPinOption string

type MotorDriver struct {
	*driver

	motorCfg         *motorConfiguration
	currentState     byte
	currentSpeed     byte
	currentDirection string
}

func NewMotorDriver(a DigitalWriter, speedPin string, opts ...interface{}) *MotorDriver {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // no error return value, so there is no better way
	return nil
}

func WithMotorAnalog() motorOptionApplier {
	_ = "STUB: not implemented"
	return *new(motorOptionApplier)
}

func WithMotorDirectionPin(pin string) motorOptionApplier {
	_ = "STUB: not implemented"
	return *new(motorOptionApplier)
}

func WithMotorForwardPin(pin string) motorOptionApplier {
	_ = "STUB: not implemented"
	return *new(motorOptionApplier)
}

func WithMotorBackwardPin(pin string) motorOptionApplier {
	_ = "STUB: not implemented"
	return *new(motorOptionApplier)
}

func (d *MotorDriver) Off() error { _ = "STUB: not implemented"; return nil }

func (d *MotorDriver) On() error { _ = "STUB: not implemented"; return nil }

func (d *MotorDriver) RunMin() error { _ = "STUB: not implemented"; return nil }

func (d *MotorDriver) RunMax() error { _ = "STUB: not implemented"; return nil }

func (d *MotorDriver) Toggle() error { _ = "STUB: not implemented"; return nil }

func (d *MotorDriver) SetSpeed(value byte) error { _ = "STUB: not implemented"; return nil }

func (d *MotorDriver) Forward(speed byte) error { _ = "STUB: not implemented"; return nil }

func (d *MotorDriver) Backward(speed byte) error { _ = "STUB: not implemented"; return nil }

func (d *MotorDriver) SetDirection(direction string) error { _ = "STUB: not implemented"; return nil }

func (d *MotorDriver) IsAnalog() bool { _ = "STUB: not implemented"; return false }

func (d *MotorDriver) IsDigital() bool { _ = "STUB: not implemented"; return false }

func (d *MotorDriver) IsOn() bool { _ = "STUB: not implemented"; return false }

func (d *MotorDriver) IsOff() bool { _ = "STUB: not implemented"; return false }

func (d *MotorDriver) Direction() string { _ = "STUB: not implemented"; return "" }

func (d *MotorDriver) Speed() byte { _ = "STUB: not implemented"; return 0 }

func (d *MotorDriver) changeState(state byte) error { _ = "STUB: not implemented"; return nil }

func (o motorModeIsAnalogOption) String() string { _ = "STUB: not implemented"; return "" }

func (o motorDirectionPinOption) String() string { _ = "STUB: not implemented"; return "" }

func (o motorForwardPinOption) String() string { _ = "STUB: not implemented"; return "" }

func (o motorBackwardPinOption) String() string { _ = "STUB: not implemented"; return "" }

func (o motorModeIsAnalogOption) apply(cfg *motorConfiguration) { _ = "STUB: not implemented"; return }

func (o motorDirectionPinOption) apply(cfg *motorConfiguration) { _ = "STUB: not implemented"; return }

func (o motorForwardPinOption) apply(cfg *motorConfiguration) { _ = "STUB: not implemented"; return }

func (o motorBackwardPinOption) apply(cfg *motorConfiguration) { _ = "STUB: not implemented"; return }
