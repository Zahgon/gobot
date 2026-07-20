package i2c

import (
	"image"
)

const ssd1306DefaultAddress = 0x3c

const (
	ssd1306Width        = 128
	ssd1306Height       = 64
	ssd1306ExternalVCC  = false
	ssd1306SetStartLine = 0x40

	ssd1306SetComOutput0 = 0xC0
	ssd1306SetComOutput1 = 0xC1
	ssd1306SetComOutput2 = 0xC2
	ssd1306SetComOutput3 = 0xC3
	ssd1306SetComOutput4 = 0xC4
	ssd1306SetComOutput5 = 0xC5
	ssd1306SetComOutput6 = 0xC6
	ssd1306SetComOutput7 = 0xC7
	ssd1306SetComOutput8 = 0xC8
	ssd1306SetContrast   = 0x81

	ssd1306SetMemoryAddressingMode = 0x20
	ssd1306ColumnAddr              = 0x21
	ssd1306PageAddr                = 0x22

	ssd1306SetSegmentRemap0     = 0xA0
	ssd1306SetSegmentRemap127   = 0xA1
	ssd1306DisplayOnResumeToRAM = 0xA4
	ssd1306SetDisplayNormal     = 0xA6
	ssd1306SetDisplayInverse    = 0xA7
	ssd1306SetDisplayOff        = 0xAE
	ssd1306SetDisplayOn         = 0xAF

	ssd1306SetDisplayClock      = 0xD5
	ssd1306SetPrechargePeriod   = 0xD9
	ssd1306SetVComDeselectLevel = 0xDB
	ssd1306SetMultiplexRatio    = 0xA8
	ssd1306SetComPins           = 0xDA
	ssd1306SetDisplayOffset     = 0xD3

	ssd1306ChargePumpSetting = 0x8D
)

type SSD1306Init struct {
	displayClock         byte
	multiplexRatio       byte
	displayOffset        byte
	startLine            byte
	chargePumpSetting    byte
	memoryAddressingMode byte
	comPins              byte
	contrast             byte
	prechargePeriod      byte
	vComDeselectLevel    byte
}

func (i *SSD1306Init) GetSequence() []byte { _ = "STUB: not implemented"; return nil }

var ssd1306Init128x64 = &SSD1306Init{
	displayClock:         0x80,
	multiplexRatio:       0x3F,
	displayOffset:        0x00,
	startLine:            0x00,
	chargePumpSetting:    0x14,
	memoryAddressingMode: 0x00,
	comPins:              0x12,
	contrast:             0xCF,
	prechargePeriod:      0xF1,
	vComDeselectLevel:    0x40,
}

var ssd1306Init128x32 = &SSD1306Init{
	displayClock:         0x80,
	multiplexRatio:       0x1F,
	displayOffset:        0x00,
	startLine:            0x00,
	chargePumpSetting:    0x14,
	memoryAddressingMode: 0x00,
	comPins:              0x02,
	contrast:             0x8F,
	prechargePeriod:      0xF1,
	vComDeselectLevel:    0x40,
}

var ssd1306Init96x16 = &SSD1306Init{
	displayClock:         0x60,
	multiplexRatio:       0x0F,
	displayOffset:        0x00,
	startLine:            0x00,
	chargePumpSetting:    0x14,
	memoryAddressingMode: 0x00,
	comPins:              0x02,
	contrast:             0x8F,
	prechargePeriod:      0xF1,
	vComDeselectLevel:    0x40,
}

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

	initSequence  *SSD1306Init
	displayWidth  int
	displayHeight int
	externalVCC   bool
	pageSize      int
	buffer        *DisplayBuffer
}

func NewSSD1306Driver(c Connector, options ...func(Config)) *SSD1306Driver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

func WithSSD1306DisplayWidth(val int) func(Config) { _ = "STUB: not implemented"; return nil }

func WithSSD1306DisplayHeight(val int) func(Config) { _ = "STUB: not implemented"; return nil }

func WithSSD1306ExternalVCC(val bool) func(Config) { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) Init() error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) On() error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) Off() error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) Clear() { _ = "STUB: not implemented"; return }

func (d *SSD1306Driver) Set(x, y, c int) { _ = "STUB: not implemented"; return }

func (d *SSD1306Driver) Reset() error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) SetContrast(contrast byte) error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) Display() error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) ShowImage(img image.Image) error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) command(b byte) error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) commands(commands []byte) error { _ = "STUB: not implemented"; return nil }

func (d *SSD1306Driver) initialize() error { _ = "STUB: not implemented"; return nil }
