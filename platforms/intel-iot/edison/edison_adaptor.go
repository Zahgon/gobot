package edison

import (
	"sync"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/platforms/adaptors"
	"gobot.io/x/gobot/v2/system"
)

const (
	defaultI2cBusNumber      = 6
	defaultI2cBusNumberOther = 1
)

type mux struct {
	pin   int
	value int
}

type sysfsPin struct {
	pin          int
	resistor     int
	levelShifter int
	pwmPin       int
	mux          []mux
}

type Adaptor struct {
	*adaptors.AnalogPinsAdaptor
	*adaptors.PWMPinsAdaptor
	*adaptors.I2cBusAdaptor

	name                  string
	board                 string
	sys                   *system.Accesser
	mutex                 sync.Mutex
	pinMap                map[string]sysfsPin
	tristate              gobot.DigitalPinner
	digitalPins           map[int]gobot.DigitalPinner
	arduinoI2cInitialized bool
}

func NewAdaptor(opts ...interface{}) *Adaptor { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Name() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }

func (a *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) DigitalRead(pin string) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (a *Adaptor) DigitalWrite(pin string, val byte) error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) DigitalPin(id string) (gobot.DigitalPinner, error) {
	_ = "STUB: not implemented"
	return *new(gobot.DigitalPinner), nil
}

func (a *Adaptor) AnalogRead(pin string) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (a *Adaptor) validateAndSetupI2cBusNumber(busNr int) error {
	_ = "STUB: not implemented"
	return nil
}

func (a *Adaptor) arduinoSetup() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) arduinoI2CSetup() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) digitalPin(id string, o ...func(gobot.DigitalPinOptioner) bool) (gobot.DigitalPinner, error) {
	_ = "STUB: not implemented"
	return *new(gobot.DigitalPinner), nil
}

func (a *Adaptor) ensureDigitalPin(idx int, o ...func(gobot.DigitalPinOptioner) bool) error {
	_ = "STUB: not implemented"
	return nil
}

func pwmPinInitializer(_ string, pin gobot.PWMPinner) error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) translateAnalogPin(pin string) (string, bool, uint16, error) {
	_ = "STUB: not implemented"
	return "", false, 0, nil
}

func (a *Adaptor) translateAndMuxPWMPin(id string) (string, int, error) {
	_ = "STUB: not implemented"
	return "", 0, nil
}

func (a *Adaptor) newUnexportedDigitalPin(i int, o ...func(gobot.DigitalPinOptioner) bool) error {
	_ = "STUB: not implemented"
	return nil
}

func (a *Adaptor) newExportedDigitalPin(
	pin int,
	o ...func(gobot.DigitalPinOptioner) bool,
) (gobot.DigitalPinner, error) {
	_ = "STUB: not implemented"
	return *new(gobot.DigitalPinner), nil
}

func (a *Adaptor) changePinMode(pin, mode string) error { _ = "STUB: not implemented"; return nil }

//nolint:staticcheck // for historical reasons

func (a *Adaptor) digitalWrite(pin string, val byte) error { _ = "STUB: not implemented"; return nil }
