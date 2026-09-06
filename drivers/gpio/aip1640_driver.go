package gpio

import (
	"gobot.io/x/gobot/v2"
)

const (
	AIP1640DataCmd  = 0x40
	AIP1640DispCtrl = 0x88
	AIP1640AddrCmd  = 0xC0

	AIP1640FixedAddr = 0x04
)

type AIP1640Driver struct {
	*driver

	pinClock  *DirectPinDriver
	pinData   *DirectPinDriver
	intensity byte
	buffer    [8]byte
}

func NewAIP1640Driver(a gobot.Connection, clockPin string, dataPin string, opts ...interface{}) *AIP1640Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *AIP1640Driver) SetIntensity(level byte) { _ = "STUB: not implemented"; return }

func (d *AIP1640Driver) Display() error { _ = "STUB: not implemented"; return nil }

func (d *AIP1640Driver) Clear() { _ = "STUB: not implemented"; return }

func (d *AIP1640Driver) DrawPixel(x, y byte, enabled bool) { _ = "STUB: not implemented"; return }

func (d *AIP1640Driver) DrawRow(row, data byte) { _ = "STUB: not implemented"; return }

func (d *AIP1640Driver) DrawMatrix(data [8]byte) { _ = "STUB: not implemented"; return }

func (d *AIP1640Driver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *AIP1640Driver) sendCommand(cmd byte) error { _ = "STUB: not implemented"; return nil }

func (d *AIP1640Driver) sendData(address byte, data byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *AIP1640Driver) send(data byte) error { _ = "STUB: not implemented"; return nil }
