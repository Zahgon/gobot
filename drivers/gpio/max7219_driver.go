package gpio

import (
	"gobot.io/x/gobot/v2"
)

const (
	MAX7219Digit0 = 0x01
	MAX7219Digit1 = 0x02
	MAX7219Digit2 = 0x03
	MAX7219Digit3 = 0x04
	MAX7219Digit4 = 0x05
	MAX7219Digit5 = 0x06
	MAX7219Digit6 = 0x07
	MAX7219Digit7 = 0x08

	MAX7219DecodeMode  = 0x09
	MAX7219Intensity   = 0x0a
	MAX7219ScanLimit   = 0x0b
	MAX7219Shutdown    = 0x0c
	MAX7219DisplayTest = 0x0f
)

type MAX7219Driver struct {
	*driver

	pinClock *DirectPinDriver
	pinData  *DirectPinDriver
	pinCS    *DirectPinDriver
	count    uint
}

func NewMAX7219Driver(
	a gobot.Connection,
	clockPin, dataPin, csPin string,
	count uint,
	opts ...interface{},
) *MAX7219Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MAX7219Driver) SetIntensity(level byte) error { _ = "STUB: not implemented"; return nil }

func (d *MAX7219Driver) ClearAll() error { _ = "STUB: not implemented"; return nil }

func (d *MAX7219Driver) ClearOne(which uint) error { _ = "STUB: not implemented"; return nil }

func (d *MAX7219Driver) All(address byte, data byte) error { _ = "STUB: not implemented"; return nil }

func (d *MAX7219Driver) One(which uint, address byte, data byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *MAX7219Driver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *MAX7219Driver) send(data byte) error { _ = "STUB: not implemented"; return nil }
