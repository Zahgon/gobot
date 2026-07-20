//go:build libusb
// +build libusb

package digispark

import (
	"sync"
)

type digisparkI2cConnection struct {
	address uint8
	adaptor *Adaptor
	mtx     sync.Mutex
}

func NewDigisparkI2cConnection(adaptor *Adaptor, address uint8) *digisparkI2cConnection {
	_ = "STUB: not implemented"
	return nil
}

func (c *digisparkI2cConnection) Init() error { _ = "STUB: not implemented"; return nil }

func (c *digisparkI2cConnection) Test(address uint8) error { _ = "STUB: not implemented"; return nil }

func (c *digisparkI2cConnection) UpdateDelay(duration uint) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *digisparkI2cConnection) Read(b []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *digisparkI2cConnection) Write(data []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *digisparkI2cConnection) Close() error { _ = "STUB: not implemented"; return nil }

func (c *digisparkI2cConnection) ReadByte() (byte, error) { _ = "STUB: not implemented"; return 0, nil }

func (c *digisparkI2cConnection) ReadByteData(reg uint8) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *digisparkI2cConnection) ReadWordData(reg uint8) (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *digisparkI2cConnection) ReadBlockData(reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *digisparkI2cConnection) WriteByte(val byte) error { _ = "STUB: not implemented"; return nil }

func (c *digisparkI2cConnection) WriteByteData(reg uint8, val byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *digisparkI2cConnection) WriteWordData(reg uint8, val uint16) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // ok here
//nolint:gosec // ok here

func (c *digisparkI2cConnection) WriteBlockData(reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *digisparkI2cConnection) WriteBytes(buf []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *digisparkI2cConnection) readAndCheckCount(buf []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *digisparkI2cConnection) writeAndCheckCount(buf []byte, finalStop bool) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *digisparkI2cConnection) readInternal(b []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *digisparkI2cConnection) writeInternal(data []byte, finalStop bool) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}
