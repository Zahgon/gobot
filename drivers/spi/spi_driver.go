package spi

import (
	"sync"

	"gobot.io/x/gobot/v2"
)

const (
	NotInitialized = -1
)

type Connector interface {
	GetSpiConnection(busNum, chip, mode, bits int, maxSpeed int64) (device Connection, err error)

	SpiDefaultBusNumber() int

	SpiDefaultChipNumber() int

	SpiDefaultMode() int

	SpiDefaultBitCount() int

	SpiDefaultMaxSpeed() int64
}

type Connection gobot.SpiOperations

type Config interface {
	SetBusNumber(bus int)

	GetBusNumberOrDefault(def int) int

	SetChipNumber(chip int)

	GetChipNumberOrDefault(def int) int

	SetMode(mode int)

	GetModeOrDefault(def int) int

	SetBitCount(count int)

	GetBitCountOrDefault(def int) int

	SetSpeed(speed int64)

	GetSpeedOrDefault(def int64) int64
}

type Driver struct {
	Config
	gobot.Commander

	name       string
	connector  Connector
	connection Connection
	afterStart func() error
	beforeHalt func() error
	mutex      sync.Mutex
}

func NewDriver(a Connector, name string, options ...func(Config)) *Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) Name() string { _ = "STUB: not implemented"; return "" }

func (d *Driver) SetName(n string) { _ = "STUB: not implemented"; return }

func (d *Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (d *Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) readCommandData(command []byte, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:unused // ok for now
func (d *Driver) readByteData(reg uint8) (uint8, error) { _ = "STUB: not implemented"; return 0, nil }

//nolint:unused // ok for now
func (d *Driver) readBlockData(reg uint8, data []byte) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) writeByte(val byte) error { _ = "STUB: not implemented"; return nil }

//nolint:unused // ok for now
func (d *Driver) writeByteData(reg byte, data byte) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) writeBlockData(reg byte, data []byte) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) writeBytes(data []byte) error { _ = "STUB: not implemented"; return nil }
