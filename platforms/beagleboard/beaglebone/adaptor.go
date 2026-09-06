package beaglebone

import (
	"sync"

	"gobot.io/x/gobot/v2/platforms/adaptors"
	"gobot.io/x/gobot/v2/system"
)

const (
	pwmPeriodDefault = 500000

	defaultI2cBusNumber = 2

	defaultSpiBusNumber  = 0
	defaultSpiChipNumber = 0
	defaultSpiMode       = 0
	defaultSpiBitsNumber = 8
	defaultSpiMaxSpeed   = 500000
)

type Adaptor struct {
	*adaptors.AnalogPinsAdaptor
	*adaptors.DigitalPinsAdaptor
	*adaptors.PWMPinsAdaptor
	*adaptors.I2cBusAdaptor
	*adaptors.SpiBusAdaptor

	name   string
	sys    *system.Accesser
	mutex  *sync.Mutex
	usrLed string
}

func NewAdaptor(opts ...interface{}) *Adaptor { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Name() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }

func (a *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) DigitalWrite(id string, val byte) error { _ = "STUB: not implemented"; return nil }

//nolint:staticcheck // for historical reasons

func (a *Adaptor) translateAndMuxDigitalPin(id string) (string, int, error) {
	_ = "STUB: not implemented"
	return "", 0, nil
}

func (a *Adaptor) getTranslateAndMuxPWMPinFunc(
	pwmPinTranslate func(id string) (string, int, error),
) func(id string) (string, int, error) {
	_ = "STUB: not implemented"
	return nil
}

func (a *Adaptor) muxPin(pin, cmd string) error { _ = "STUB: not implemented"; return nil }

//nolint:staticcheck // for historical reasons
