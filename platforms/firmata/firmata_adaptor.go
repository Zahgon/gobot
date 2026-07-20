//go:build !windows
// +build !windows

package firmata

import (
	"io"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/i2c"
	"gobot.io/x/gobot/v2/platforms/firmata/client"
)

type firmataBoard interface {
	Connect(conn io.ReadWriteCloser) error
	Disconnect() error
	Pins() []client.Pin
	AnalogWrite(pin int, value int) error
	SetPinMode(pin int, mode int) error
	ReportAnalog(pin int, state int) error
	ReportDigital(pin int, state int) error
	DigitalWrite(pin int, value int) error
	I2cRead(address int, numBytes int) error
	I2cWrite(address int, data []byte) error
	I2cConfig(delay int) error
	ServoConfig(pin int, maximum int, minimum int) error
	WriteSysex(data []byte) error
	gobot.Eventer
}

type FirmataAdaptor interface {
	Connect() error
	Finalize() error
	Name() string
	SetName(n string)
	WriteSysex(data []byte) error
	gobot.Eventer
}

type Adaptor struct {
	gobot.Eventer

	name       string
	port       string
	Board      firmataBoard
	conn       io.ReadWriteCloser
	PortOpener func(port string) (io.ReadWriteCloser, error)
}

func NewAdaptor(args ...interface{}) *Adaptor { _ = "STUB: not implemented"; return nil }

func (f *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (f *Adaptor) Disconnect() error { _ = "STUB: not implemented"; return nil }

func (f *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (f *Adaptor) Port() string { _ = "STUB: not implemented"; return "" }

func (f *Adaptor) Name() string { _ = "STUB: not implemented"; return "" }

func (f *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }

func (f *Adaptor) ServoConfig(pin string, minimum, maximum int) error {
	_ = "STUB: not implemented"
	return nil
}

func (f *Adaptor) ServoWrite(pin string, angle byte) error { _ = "STUB: not implemented"; return nil }

func (f *Adaptor) PwmWrite(pin string, level byte) error { _ = "STUB: not implemented"; return nil }

func (f *Adaptor) DigitalWrite(pin string, level byte) error { _ = "STUB: not implemented"; return nil }

func (f *Adaptor) DigitalRead(pin string) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (f *Adaptor) AnalogRead(pin string) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (f *Adaptor) WriteSysex(data []byte) error { _ = "STUB: not implemented"; return nil }

func (f *Adaptor) digitalPin(pin int) int { _ = "STUB: not implemented"; return 0 }

func (f *Adaptor) GetI2cConnection(address int, bus int) (i2c.Connection, error) {
	_ = "STUB: not implemented"
	return *new(i2c.Connection), nil
}

func (f *Adaptor) DefaultI2cBus() int { _ = "STUB: not implemented"; return 0 }
