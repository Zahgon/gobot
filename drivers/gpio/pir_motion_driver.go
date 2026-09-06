package gpio

import (
	"time"

	"gobot.io/x/gobot/v2"
)

type pirMotionOptionApplier interface {
	apply(cfg *pirMotionConfiguration)
}

type pirMotionConfiguration struct {
	readInterval time.Duration
}

type pirMotionReadIntervalOption time.Duration

type PIRMotionDriver struct {
	*driver
	gobot.Eventer

	pirMotionCfg *pirMotionConfiguration
	active       bool
	halt         chan struct{}
}

func NewPIRMotionDriver(a DigitalReader, pin string, opts ...interface{}) *PIRMotionDriver {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // no error return value, so there is no better way
	return nil
}

func WithPIRMotionPollInterval(interval time.Duration) pirMotionOptionApplier {
	_ = "STUB: not implemented"
	return *new(pirMotionOptionApplier)
}

func (d *PIRMotionDriver) Active() bool { _ = "STUB: not implemented"; return false }

func (d *PIRMotionDriver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *PIRMotionDriver) shutdown() error { _ = "STUB: not implemented"; return nil }

func (d *PIRMotionDriver) update(newValue int) { _ = "STUB: not implemented"; return }

func (o pirMotionReadIntervalOption) String() string { _ = "STUB: not implemented"; return "" }

func (o pirMotionReadIntervalOption) apply(cfg *pirMotionConfiguration) {
	_ = "STUB: not implemented"
	return
}
