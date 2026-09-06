package gpio

import (
	"time"

	"gobot.io/x/gobot/v2"
)

type buttonOptionApplier interface {
	apply(cfg *buttonConfiguration)
}

type buttonConfiguration struct {
	readInterval time.Duration
	defaultState int
}

type buttonReadIntervalOption time.Duration

type buttonDefaultStateOption int

type ButtonDriver struct {
	*driver
	gobot.Eventer

	buttonCfg *buttonConfiguration
	active    bool
	halt      chan struct{}
}

func NewButtonDriver(a DigitalReader, pin string, opts ...interface{}) *ButtonDriver {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // no error return value, so there is no better way
	return nil
}

func WithButtonPollInterval(interval time.Duration) buttonOptionApplier {
	_ = "STUB: not implemented"
	return *new(buttonOptionApplier)
}

func WithButtonDefaultState(s int) buttonOptionApplier {
	_ = "STUB: not implemented"
	return *new(buttonOptionApplier)
}

func (d *ButtonDriver) Active() bool { _ = "STUB: not implemented"; return false }

func (d *ButtonDriver) SetDefaultState(s int) { _ = "STUB: not implemented"; return }

func (d *ButtonDriver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *ButtonDriver) shutdown() error { _ = "STUB: not implemented"; return nil }

func (d *ButtonDriver) update(newValue int) { _ = "STUB: not implemented"; return }

func (o buttonReadIntervalOption) String() string { _ = "STUB: not implemented"; return "" }

func (o buttonDefaultStateOption) String() string { _ = "STUB: not implemented"; return "" }

func (o buttonReadIntervalOption) apply(cfg *buttonConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o buttonDefaultStateOption) apply(cfg *buttonConfiguration) {
	_ = "STUB: not implemented"
	return
}
