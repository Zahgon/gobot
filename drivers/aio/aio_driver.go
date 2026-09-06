package aio

import (
	"sync"

	"gobot.io/x/gobot/v2"
)

const (
	Error = "error"

	Data = "data"

	Value = "value"

	Vibration = "vibration"
)

type AnalogReader interface {
	AnalogRead(pin string) (val int, err error)
}

type AnalogWriter interface {
	AnalogWrite(pin string, val int) error
}

type optionApplier interface {
	apply(cfg *configuration)
}

type configuration struct {
	name string
}

type nameOption string

type driver struct {
	gobot.Commander

	driverCfg  *configuration
	connection interface{}
	afterStart func() error
	beforeHalt func() error
	mutex      *sync.Mutex
}

func newDriver(a interface{}, name string) *driver { _ = "STUB: not implemented"; return nil }

func WithName(name string) optionApplier { _ = "STUB: not implemented"; return *new(optionApplier) }

func (d *driver) Name() string { _ = "STUB: not implemented"; return "" }

func (d *driver) SetName(name string) { _ = "STUB: not implemented"; return }

func (d *driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (d *driver) Start() error { _ = "STUB: not implemented"; return nil }

func (d *driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (o nameOption) apply(c *configuration) { _ = "STUB: not implemented"; return }
