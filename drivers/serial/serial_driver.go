package serial

import (
	"sync"

	"gobot.io/x/gobot/v2"
)

type SerialReader interface {
	SerialRead(b []byte) (n int, err error)
}

type SerialWriter interface {
	SerialWrite(b []byte) (n int, err error)
}

type OptionApplier interface {
	apply(cfg *configuration)
}

type configuration struct {
	name string
}

type nameOption string

type Driver struct {
	gobot.Commander

	connection interface{}
	driverCfg  *configuration
	afterStart func() error
	beforeHalt func() error
	mutex      *sync.Mutex
}

func NewDriver(a interface{}, name string,
	afterStart func() error, beforeHalt func() error,
	opts ...OptionApplier,
) *Driver {
	_ = "STUB: not implemented"
	return nil
}

func WithName(name string) OptionApplier { _ = "STUB: not implemented"; return *new(OptionApplier) }

func (d *Driver) Name() string { _ = "STUB: not implemented"; return "" }

func (d *Driver) SetName(name string) { _ = "STUB: not implemented"; return }

func (d *Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (d *Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Mutex() *sync.Mutex { _ = "STUB: not implemented"; return nil }

func (o nameOption) apply(c *configuration) { _ = "STUB: not implemented"; return }
