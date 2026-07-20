package spi

import (
	"image/color"
)

type APA102Driver struct {
	*Driver

	vals       []color.RGBA
	brightness uint8
}

func NewAPA102Driver(a Connector, count int, bright uint8, options ...func(Config)) *APA102Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *APA102Driver) SetRGBA(i int, v color.RGBA) { _ = "STUB: not implemented"; return }

func (d *APA102Driver) SetBrightness(i uint8) { _ = "STUB: not implemented"; return }

func (d *APA102Driver) Brightness() uint8 { _ = "STUB: not implemented"; return 0 }

func (d *APA102Driver) Draw() error { _ = "STUB: not implemented"; return nil }
