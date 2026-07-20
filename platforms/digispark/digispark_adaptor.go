//go:build libusb
// +build libusb

package digispark

import (
	"errors"

	"gobot.io/x/gobot/v2/drivers/i2c"
)

var ErrConnection = errors.New("connection error")

type Adaptor struct {
	name       string
	littleWire lw
	servo      bool
	pwm        bool
	i2c        bool
	connect    func(*Adaptor) error
}

func NewAdaptor() *Adaptor { _ = "STUB: not implemented"; return nil }

//nolint:forcetypeassert // ok here

func (d *Adaptor) Name() string { _ = "STUB: not implemented"; return "" }

func (d *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }

func (d *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (d *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (d *Adaptor) DigitalWrite(pin string, level byte) error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

func (d *Adaptor) PwmWrite(pin string, value byte) error { _ = "STUB: not implemented"; return nil }

func (d *Adaptor) ServoWrite(pin string, angle uint8) error { _ = "STUB: not implemented"; return nil }

func (d *Adaptor) GetI2cConnection(address int, bus int) (i2c.Connection, error) {
	_ = "STUB: not implemented"
	return *new(i2c.Connection), nil
}

//nolint:gosec // TODO: fix later

func (d *Adaptor) DefaultI2cBus() int { _ = "STUB: not implemented"; return 0 }
