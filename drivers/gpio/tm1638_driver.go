package gpio

import (
	"gobot.io/x/gobot/v2"
)

const (
	TM1638None = iota
	TM1638Red
	TM1638Green
)

const (
	TM1638DataCmd  = 0x40
	TM1638DispCtrl = 0x80
	TM1638AddrCmd  = 0xC0

	TM1638WriteDisp = 0x00
	TM1638ReadKeys  = 0x02
	TM1638FixedAddr = 0x04
)

type TM1638Driver struct {
	*driver

	pinClock  *DirectPinDriver
	pinData   *DirectPinDriver
	pinStrobe *DirectPinDriver
	fonts     map[string]byte
}

func NewTM1638Driver(a gobot.Connection, clockPin, dataPin, strobePin string, opts ...interface{}) *TM1638Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *TM1638Driver) SetLED(color byte, pos byte) error { _ = "STUB: not implemented"; return nil }

func (d *TM1638Driver) SetDisplay(data []byte) error { _ = "STUB: not implemented"; return nil }

func (d *TM1638Driver) SetDisplayText(text string) error { _ = "STUB: not implemented"; return nil }

func (d *TM1638Driver) SendChar(pos byte, data byte, dot bool) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *TM1638Driver) AddFonts(fonts map[string]byte) { _ = "STUB: not implemented"; return }

func (d *TM1638Driver) ClearFonts() { _ = "STUB: not implemented"; return }

func (d *TM1638Driver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *TM1638Driver) fromStringToByteArray(str string) []byte {
	_ = "STUB: not implemented"
	return nil
}

func (d *TM1638Driver) sendData(address byte, data byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *TM1638Driver) sendCommand(cmd byte) error { _ = "STUB: not implemented"; return nil }

func (d *TM1638Driver) send(data byte) error { _ = "STUB: not implemented"; return nil }

func NewTM1638Fonts() map[string]byte { _ = "STUB: not implemented"; return nil }
