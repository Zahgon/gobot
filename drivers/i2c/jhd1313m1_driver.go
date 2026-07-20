package i2c

import (
	"fmt"

	"gobot.io/x/gobot/v2"
)

const (
	REG_RED   = 0x04
	REG_GREEN = 0x03
	REG_BLUE  = 0x02

	LCD_CLEARDISPLAY        = 0x01
	LCD_RETURNHOME          = 0x02
	LCD_ENTRYMODESET        = 0x04
	LCD_DISPLAYCONTROL      = 0x08
	LCD_CURSORSHIFT         = 0x10
	LCD_FUNCTIONSET         = 0x20
	LCD_SETCGRAMADDR        = 0x40
	LCD_SETDDRAMADDR        = 0x80
	LCD_ENTRYRIGHT          = 0x00
	LCD_ENTRYLEFT           = 0x02
	LCD_ENTRYSHIFTINCREMENT = 0x01
	LCD_ENTRYSHIFTDECREMENT = 0x00
	LCD_DISPLAYON           = 0x04
	LCD_DISPLAYOFF          = 0x00
	LCD_CURSORON            = 0x02
	LCD_CURSOROFF           = 0x00
	LCD_BLINKON             = 0x01
	LCD_BLINKOFF            = 0x00
	LCD_DISPLAYMOVE         = 0x08
	LCD_CURSORMOVE          = 0x00
	LCD_MOVERIGHT           = 0x04
	LCD_MOVELEFT            = 0x00
	LCD_2LINE               = 0x08
	LCD_CMD                 = 0x80
	LCD_DATA                = 0x40

	LCD_2NDLINEOFFSET = 0x40
)

var CustomLCDChars = map[string][8]byte{
	"é":       {130, 132, 142, 145, 159, 144, 142, 128},
	"è":       {136, 132, 142, 145, 159, 144, 142, 128},
	"ê":       {132, 138, 142, 145, 159, 144, 142, 128},
	"à":       {136, 134, 128, 142, 145, 147, 141, 128},
	"â":       {132, 138, 128, 142, 145, 147, 141, 128},
	"á":       {2, 4, 14, 1, 15, 17, 15, 0},
	"î":       {132, 138, 128, 140, 132, 132, 142, 128},
	"í":       {2, 4, 12, 4, 4, 4, 14, 0},
	"û":       {132, 138, 128, 145, 145, 147, 141, 128},
	"ù":       {136, 134, 128, 145, 145, 147, 141, 128},
	"ñ":       {14, 0, 22, 25, 17, 17, 17, 0},
	"ó":       {2, 4, 14, 17, 17, 17, 14, 0},
	"heart":   {0, 10, 31, 31, 31, 14, 4, 0},
	"smiley":  {0, 0, 10, 0, 0, 17, 14, 0},
	"frowney": {0, 0, 10, 0, 0, 0, 14, 17},
}

//nolint:staticcheck // prefix of the driver preferred for unexposed error
var jhd1313m1ErrInvalidPosition = fmt.Errorf("invalid position value")

type JHD1313M1Driver struct {
	Config
	gobot.Commander

	name          string
	connector     Connector
	lcdAddress    int
	lcdConnection Connection
	rgbAddress    int
	rgbConnection Connection
}

func NewJHD1313M1Driver(a Connector, options ...func(Config)) *JHD1313M1Driver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

func (d *JHD1313M1Driver) Name() string { _ = "STUB: not implemented"; return "" }

func (d *JHD1313M1Driver) SetName(n string) { _ = "STUB: not implemented"; return }

func (d *JHD1313M1Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (d *JHD1313M1Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (d *JHD1313M1Driver) SetRGB(r, g, b int) error { _ = "STUB: not implemented"; return nil }

func (d *JHD1313M1Driver) Clear() error { _ = "STUB: not implemented"; return nil }

func (d *JHD1313M1Driver) Home() error { _ = "STUB: not implemented"; return nil }

func (d *JHD1313M1Driver) Write(message string) error { _ = "STUB: not implemented"; return nil }

func (d *JHD1313M1Driver) SetPosition(pos int) error { _ = "STUB: not implemented"; return nil }

func (d *JHD1313M1Driver) Scroll(lr bool) error { _ = "STUB: not implemented"; return nil }

func (d *JHD1313M1Driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (d *JHD1313M1Driver) SetCustomChar(pos int, charMap [8]byte) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // checked before

func (d *JHD1313M1Driver) setReg(command int, data int) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *JHD1313M1Driver) command(buf []byte) error { _ = "STUB: not implemented"; return nil }
