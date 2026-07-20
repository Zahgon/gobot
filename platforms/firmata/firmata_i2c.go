//go:build !windows
// +build !windows

package firmata

import (
	"sync"
)

type firmataI2cConnection struct {
	address int
	adaptor *Adaptor
	mtx     sync.Mutex
}

func NewFirmataI2cConnection(adaptor *Adaptor, address int) *firmataI2cConnection {
	_ = "STUB: not implemented"
	return nil
}

func (c *firmataI2cConnection) Read(b []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *firmataI2cConnection) Write(data []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *firmataI2cConnection) Close() error { _ = "STUB: not implemented"; return nil }

func (c *firmataI2cConnection) ReadByte() (byte, error) { _ = "STUB: not implemented"; return 0, nil }

func (c *firmataI2cConnection) ReadByteData(reg uint8) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *firmataI2cConnection) ReadWordData(reg uint8) (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *firmataI2cConnection) ReadBlockData(reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *firmataI2cConnection) WriteByte(val byte) error { _ = "STUB: not implemented"; return nil }

func (c *firmataI2cConnection) WriteByteData(reg uint8, val byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *firmataI2cConnection) WriteWordData(reg uint8, val uint16) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // ok here
//nolint:gosec // ok here

func (c *firmataI2cConnection) WriteBlockData(reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *firmataI2cConnection) WriteBytes(buf []byte) error { _ = "STUB: not implemented"; return nil }

func (c *firmataI2cConnection) readAndCheckCount(buf []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *firmataI2cConnection) writeAndCheckCount(buf []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *firmataI2cConnection) readInternal(b []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

//nolint:forcetypeassert // ok here

func (c *firmataI2cConnection) writeInternal(data []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}
