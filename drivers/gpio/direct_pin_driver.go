package gpio

import (
	"gobot.io/x/gobot/v2"
)

type DirectPinDriver struct {
	*driver
}

func NewDirectPinDriver(a gobot.Connection, pin string, opts ...interface{}) *DirectPinDriver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

func (d *DirectPinDriver) Off() error { _ = "STUB: not implemented"; return nil }

func (d *DirectPinDriver) On() error { _ = "STUB: not implemented"; return nil }

func (d *DirectPinDriver) DigitalRead() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *DirectPinDriver) DigitalWrite(level byte) error { _ = "STUB: not implemented"; return nil }

func (d *DirectPinDriver) PwmWrite(level byte) error { _ = "STUB: not implemented"; return nil }

func (d *DirectPinDriver) ServoWrite(level byte) error { _ = "STUB: not implemented"; return nil }
