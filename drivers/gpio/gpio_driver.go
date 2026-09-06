package gpio

import (
	"errors"
	"sync"

	"gobot.io/x/gobot/v2"
)

var (
	ErrServoWriteUnsupported = errors.New("ServoWrite is not supported by this platform")

	ErrPwmWriteUnsupported = errors.New("PwmWrite is not supported by this platform")

	ErrDigitalWriteUnsupported = errors.New("DigitalWrite is not supported by this platform")

	ErrDigitalReadUnsupported = errors.New("DigitalRead is not supported by this platform")
)

const (
	Error = "error"

	ButtonRelease = "release"

	ButtonPush = "push"

	MotionDetected = "motion-detected"

	MotionStopped = "motion-stopped"
)

type PwmWriter interface {
	PwmWrite(pin string, val byte) error
}

type ServoWriter interface {
	ServoWrite(pin string, val byte) error
}

type DigitalWriter interface {
	DigitalWrite(pin string, val byte) error
}

type DigitalReader interface {
	DigitalRead(pin string) (val int, err error)
}

type optionApplier interface {
	apply(cfg *configuration)
}

type configuration struct {
	name string
	pin  string
}

type nameOption string

type pinOption string

type driver struct {
	gobot.Commander

	driverCfg  *configuration
	connection gobot.Adaptor
	afterStart func() error
	beforeHalt func() error
	mutex      *sync.Mutex
}

func newDriver(a gobot.Adaptor, name string, opts ...interface{}) *driver {
	_ = "STUB: not implemented"
	return nil
}

func WithName(name string) optionApplier { _ = "STUB: not implemented"; return *new(optionApplier) }

func withPin(pin string) optionApplier { _ = "STUB: not implemented"; return *new(optionApplier) }

func (d *driver) Name() string { _ = "STUB: not implemented"; return "" }

func (d *driver) SetName(name string) { _ = "STUB: not implemented"; return }

func (d *driver) Pin() string { _ = "STUB: not implemented"; return "" }

func (d *driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (d *driver) Start() error { _ = "STUB: not implemented"; return nil }

func (d *driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (d *driver) digitalRead(pin string) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *driver) digitalWrite(pin string, val byte) error { _ = "STUB: not implemented"; return nil }

func (d *driver) pwmWrite(pin string, level byte) error { _ = "STUB: not implemented"; return nil }

func (d *driver) servoWrite(pin string, level byte) error { _ = "STUB: not implemented"; return nil }

func (o nameOption) String() string { _ = "STUB: not implemented"; return "" }

func (o pinOption) String() string { _ = "STUB: not implemented"; return "" }

func (o nameOption) apply(c *configuration) { _ = "STUB: not implemented"; return }

func (o pinOption) apply(c *configuration) { _ = "STUB: not implemented"; return }
