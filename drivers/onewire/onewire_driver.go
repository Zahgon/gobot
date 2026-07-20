package onewire

import (
	"sync"

	"gobot.io/x/gobot/v2"
)

type connector interface {
	GetOneWireConnection(familyCode byte, serialNumber uint64) (Connection, error)
}

type Connection gobot.OneWireOperations

type optionApplier interface {
	apply(cfg *configuration)
}

type configuration struct {
	name         string
	familyCode   byte
	serialNumber uint64
}

type nameOption string

type driver struct {
	gobot.Commander

	driverCfg  *configuration
	connector  connector
	connection Connection
	afterStart func() error
	beforeHalt func() error
	mutex      *sync.Mutex
}

func newDriver(a connector, name string, familyCode byte, serialNumber uint64, opts ...interface{}) *driver {
	_ = "STUB: not implemented"
	return nil
}

func WithName(name string) optionApplier { _ = "STUB: not implemented"; return *new(optionApplier) }

func (d *driver) Name() string { _ = "STUB: not implemented"; return "" }

func (d *driver) SetName(name string) { _ = "STUB: not implemented"; return }

func (d *driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (d *driver) Start() error { _ = "STUB: not implemented"; return nil }

func (d *driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (d *driver) id() (string, error) { _ = "STUB: not implemented"; return "", nil }

//nolint:unused // ok for now
func (d *driver) readData(command string, data []byte) error { _ = "STUB: not implemented"; return nil }

//nolint:unused // ok for now
func (d *driver) writeData(command string, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *driver) readInteger(command string) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *driver) writeInteger(command string, val int) error { _ = "STUB: not implemented"; return nil }

func (o nameOption) String() string { _ = "STUB: not implemented"; return "" }

func (o nameOption) apply(c *configuration) { _ = "STUB: not implemented"; return }
