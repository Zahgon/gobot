package gpio

const easyDriverDebug = false

type easyOptionApplier interface {
	apply(cfg *easyConfiguration)
}

type easyConfiguration struct {
	dirPin   string
	enPin    string
	sleepPin string
}

type easyDirPinOption string

type easyEnPinOption string

type easySleepPinOption string

type EasyDriver struct {
	*StepperDriver

	easyCfg      *easyConfiguration
	stepPin      string
	anglePerStep float32
	sleeping     bool
}

func NewEasyDriver(a DigitalWriter, anglePerStep float32, stepPin string, opts ...interface{}) *EasyDriver {
	_ = "STUB: not implemented"
	return nil
}

func WithEasyDirectionPin(pin string) easyOptionApplier {
	_ = "STUB: not implemented"
	return *new(easyOptionApplier)
}

func WithEasyEnablePin(pin string) easyOptionApplier {
	_ = "STUB: not implemented"
	return *new(easyOptionApplier)
}

func WithEasySleepPin(pin string) easyOptionApplier {
	_ = "STUB: not implemented"
	return *new(easyOptionApplier)
}

func (d *EasyDriver) SetDirection(direction string) error { _ = "STUB: not implemented"; return nil }

func (d *EasyDriver) Enable() error { _ = "STUB: not implemented"; return nil }

func (d *EasyDriver) Disable() error { _ = "STUB: not implemented"; return nil }

func (d *EasyDriver) IsEnabled() bool { _ = "STUB: not implemented"; return false }

func (d *EasyDriver) Wake() error { _ = "STUB: not implemented"; return nil }

func (d *EasyDriver) IsSleeping() bool { _ = "STUB: not implemented"; return false }

func (d *EasyDriver) onePinStepping() error { _ = "STUB: not implemented"; return nil }

func (d *EasyDriver) sleepWithSleepPin() error { _ = "STUB: not implemented"; return nil }

func (o easyDirPinOption) String() string { _ = "STUB: not implemented"; return "" }

func (o easyEnPinOption) String() string { _ = "STUB: not implemented"; return "" }

func (o easySleepPinOption) String() string { _ = "STUB: not implemented"; return "" }

func (o easyDirPinOption) apply(cfg *easyConfiguration) { _ = "STUB: not implemented"; return }

func (o easyEnPinOption) apply(cfg *easyConfiguration) { _ = "STUB: not implemented"; return }

func (o easySleepPinOption) apply(cfg *easyConfiguration) { _ = "STUB: not implemented"; return }
