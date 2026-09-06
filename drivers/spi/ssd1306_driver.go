package spi

import (
	"image"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/gpio"
)

const (
	ssd1306Width        = 128
	ssd1306Height       = 64
	ssd1306DcPin        = "16"
	ssd1306RstPin       = "18"
	ssd1306ExternalVcc  = false
	ssd1306SetStartLine = 0x40

	ssd1306SetContrast          = 0x81
	ssd1306DisplayOnResumeToRAM = 0xA4
	ssd1306DisplayOnResume      = 0xA5
	ssd1306SetDisplayNormal     = 0xA6
	ssd1306SetDisplayInverse    = 0xA7
	ssd1306SetDisplayOff        = 0xAE
	ssd1306SetDisplayOn         = 0xAF

	ssd1306RightHorizontalScroll            = 0x26
	ssd1306LeftHorizontalScroll             = 0x27
	ssd1306VerticalAndRightHorizontalScroll = 0x29
	ssd1306VerticalAndLeftHorizontalScroll  = 0x2A
	ssd1306DeactivateScroll                 = 0x2E
	ssd1306ActivateScroll                   = 0x2F
	ssd1306SetVerticalScrollArea            = 0xA3

	ssd1306SetMemoryAddressingMode = 0x20
	ssd1306ColumnAddr              = 0x21
	ssd1306PageAddr                = 0x22

	ssd1306SetSegmentRemap0   = 0xA0
	ssd1306SetSegmentRemap127 = 0xA1
	ssd1306SetMultiplexRatio  = 0xA8
	ssd1306ComScanInc         = 0xC0
	ssd1306ComScanDec         = 0xC8
	ssd1306SetDisplayOffset   = 0xD3
	ssd1306SetComPins         = 0xDA

	ssd1306SetDisplayClock      = 0xD5
	ssd1306SetPrechargePeriod   = 0xD9
	ssd1306SetVComDeselectLevel = 0xDB
	ssd1306NOOP                 = 0xE3

	ssd1306ChargePumpSetting = 0x8D
)

type DisplayBuffer struct {
	width, height, pageSize int
	buffer                  []byte
}

func NewDisplayBuffer(width, height, pageSize int) *DisplayBuffer {
	_ = "STUB: not implemented"
	return nil
}

func (d *DisplayBuffer) Size() int { _ = "STUB: not implemented"; return 0 }

func (d *DisplayBuffer) Clear() { _ = "STUB: not implemented"; return }

func (d *DisplayBuffer) SetPixel(x, y, c int) { _ = "STUB: not implemented"; return }

//nolint:gosec // TODO: fix later

func (d *DisplayBuffer) Set(buf []byte) { _ = "STUB: not implemented"; return }

type SSD1306Driver struct {
	*Driver

	dcDriver      *gpio.DirectPinDriver
	rstDriver     *gpio.DirectPinDriver
	pageSize      int
	DisplayWidth  int
	DisplayHeight int
	DCPin         string
	RSTPin        string
	ExternalVcc   bool
	buffer        *DisplayBuffer
}

func NewSSD1306Driver(a gobot.Adaptor, options ...func(Config)) *SSD1306Driver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

func WithDisplayWidth(val int) func(Config) { _ = "STUB: not implemented"; return nil }

func WithDisplayHeight(val int) func(Config) { _ = "STUB: not implemented"; return nil }

func WithDCPin(val string) func(Config) { _ = "STUB: not implemented"; return nil }

func WithRstPin(val string) func(Config) { _ = "STUB: not implemented"; return nil }

func WithExternalVCC(val bool) func(Config) { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) On() error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) Off() error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) Clear() error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) Set(x, y, c int) { _ = "STUB: not implemented"; return }

func (d *SSD1306Driver) Reset() error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) SetBufferAndDisplay(buf []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *SSD1306Driver) SetContrast(contrast byte) error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) Display() error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

func (d *SSD1306Driver) ShowImage(img image.Image) error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) command(b byte) error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) initialize() error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

func (d *SSD1306Driver) shutdown() error { _ = "STUB: not implemented"; return nil }
