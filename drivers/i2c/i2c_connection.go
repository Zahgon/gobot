package i2c

import (
	"fmt"

	"gobot.io/x/gobot/v2"
)

const (
	Error = "error"
)

const (
	BusNotInitialized = -1

	AddressNotInitialized = -1
)

var (
	ErrNotEnoughBytes = fmt.Errorf("not enough bytes read")

	ErrNotReady = fmt.Errorf("device is not ready")
)

type bitState uint8

const (
	clearBit bitState = 0x00
	setBit   bitState = 0x01
)

type Connection gobot.I2cOperations

type i2cConnection struct {
	bus     gobot.I2cSystemDevicer
	address int
}

func NewConnection(bus gobot.I2cSystemDevicer, address int) *i2cConnection {
	_ = "STUB: not implemented"
	return nil
}

func (c *i2cConnection) Read(data []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (c *i2cConnection) Write(data []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (c *i2cConnection) Close() error { _ = "STUB: not implemented"; return nil }

func (c *i2cConnection) ReadByte() (byte, error) { _ = "STUB: not implemented"; return 0, nil }

func (c *i2cConnection) ReadByteData(reg uint8) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *i2cConnection) ReadWordData(reg uint8) (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *i2cConnection) ReadBlockData(reg uint8, b []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *i2cConnection) WriteByte(val byte) error { _ = "STUB: not implemented"; return nil }

func (c *i2cConnection) WriteByteData(reg uint8, val uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *i2cConnection) WriteWordData(reg uint8, val uint16) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *i2cConnection) WriteBlockData(reg uint8, b []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *i2cConnection) WriteBytes(b []byte) error { _ = "STUB: not implemented"; return nil }

func twosComplement16Bit(uValue uint16) int16 { _ = "STUB: not implemented"; return 0 }

//nolint:gosec // ok here

func swapBytes(value uint16) uint16 { _ = "STUB: not implemented"; return 0 }
