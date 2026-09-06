package gpio

import (
	"gobot.io/x/gobot/v2"
)

const (
	HD44780_CLEARDISPLAY        = 0x01
	HD44780_RETURNHOME          = 0x02
	HD44780_ENTRYMODESET        = 0x04
	HD44780_DISPLAYCONTROL      = 0x08
	HD44780_CURSORSHIFT         = 0x10
	HD44780_FUNCTIONSET         = 0x20
	HD44780_SETCGRAMADDR        = 0x40
	HD44780_SETDDRAMADDR        = 0x80
	HD44780_ENTRYRIGHT          = 0x00
	HD44780_ENTRYLEFT           = 0x02
	HD44780_ENTRYSHIFTINCREMENT = 0x01
	HD44780_ENTRYSHIFTDECREMENT = 0x00
	HD44780_DISPLAYON           = 0x04
	HD44780_DISPLAYOFF          = 0x00
	HD44780_CURSORON            = 0x02
	HD44780_CURSOROFF           = 0x00
	HD44780_BLINKON             = 0x01
	HD44780_BLINKOFF            = 0x00
	HD44780_DISPLAYMOVE         = 0x08
	HD44780_CURSORMOVE          = 0x00
	HD44780_MOVERIGHT           = 0x04
	HD44780_MOVELEFT            = 0x00
	HD44780_1LINE               = 0x00
	HD44780_2LINE               = 0x08
	HD44780_5x8DOTS             = 0x00
	HD44780_5x10DOTS            = 0x04
	HD44780_4BITBUS             = 0x00
	HD44780_8BITBUS             = 0x10
)

const (
	HD44780_2NDLINEOFFSET = 0x40
)

type HD44780BusMode int

const (
	HD44780_4BITMODE HD44780BusMode = iota + 1
	HD44780_8BITMODE
)

type HD44780DataPin struct {
	D0 string
	D1 string
	D2 string
	D3 string
	D4 string
	D5 string
	D6 string
	D7 string
}

type hd44780OptionApplier interface {
	apply(cfg *hd44780Configuration)
}

type hd44780Configuration struct {
	pinRW string
}

type hd44780PinRWOption string

type HD44780Driver struct {
	*driver

	hd44780Cfg  *hd44780Configuration
	cols        int
	rows        int
	rowOffsets  [4]int
	busMode     HD44780BusMode
	pinRS       *DirectPinDriver
	pinEN       *DirectPinDriver
	pinRW       *DirectPinDriver
	pinDataBits []*DirectPinDriver
	displayCtrl int
	displayFunc int
	displayMode int
}

func NewHD44780Driver(
	a gobot.Connection,
	cols int,
	rows int,
	busMode HD44780BusMode,
	pinRS string,
	pinEN string,
	pinDataBits HD44780DataPin,
	opts ...interface{},
) *HD44780Driver {
	_ = "STUB: not implemented"
	return nil
}

func WithHD44780RWPin(pin string) hd44780OptionApplier {
	_ = "STUB: not implemented"
	return *new(hd44780OptionApplier)
}

func (d *HD44780Driver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) Write(message string) error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) Clear() error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) Home() error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) SetCursor(col int, row int) error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) Display(on bool) error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) Cursor(on bool) error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) Blink(on bool) error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) ScrollLeft() error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) ScrollRight() error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) LeftToRight() error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) RightToLeft() error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) SendCommand(data int) error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) WriteChar(data int) error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) CreateChar(pos int, charMap [8]byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *HD44780Driver) sendCommand(data int) error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) writeChar(data int) error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) clear() error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) setCursor(col int, row int) error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) writeDataPins(data int) error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) fallingEdge() error { _ = "STUB: not implemented"; return nil }

func (d *HD44780Driver) activateWriteMode() error { _ = "STUB: not implemented"; return nil }

func (o hd44780PinRWOption) String() string { _ = "STUB: not implemented"; return "" }

func (o hd44780PinRWOption) apply(cfg *hd44780Configuration) { _ = "STUB: not implemented"; return }
