package i2c

import (
	"sync"

	"gobot.io/x/gobot/v2"
)

type Config interface {
	SetBus(bus int)

	GetBusOrDefault(def int) int

	SetAddress(address int)

	GetAddressOrDefault(def int) int
}

type Connector interface {
	GetI2cConnection(address int, busNr int) (device Connection, err error)

	DefaultI2cBus() int
}

type Driver struct {
	Config
	gobot.Commander

	name           string
	defaultAddress int
	connector      Connector
	connection     Connection
	afterStart     func() error
	beforeHalt     func() error
	mutex          *sync.Mutex
}

func NewDriver(c Connector, name string, address int, options ...func(Config)) *Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) Name() string { _ = "STUB: not implemented"; return "" }

func (d *Driver) SetName(name string) { _ = "STUB: not implemented"; return }

func (d *Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (d *Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Write(pin string, val int) error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // ok here

//nolint:gosec // ok here

func (d *Driver) Read(pin string) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *Driver) write(data []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *Driver) writeByte(val byte) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) writeByteData(reg uint8, val byte) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) writeWordData(reg uint8, val uint16) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) writeBlockData(reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) read(data []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *Driver) readByte() (byte, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *Driver) readByteData(reg uint8) (byte, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *Driver) readWordData(reg uint8) (uint16, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *Driver) readBlockData(reg uint8, data []byte) error { _ = "STUB: not implemented"; return nil }

func driverParseRegister(pin string) (uint8, error) { _ = "STUB: not implemented"; return 0, nil }
