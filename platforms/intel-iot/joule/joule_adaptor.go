package joule

import (
	"sync"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/platforms/adaptors"
	"gobot.io/x/gobot/v2/system"
)

const (
	defaultI2cBusNumber = 0

	defaultSpiMaxSpeed = 5000
)

type sysfsPin struct {
	pin    int
	pwmPin int
}

type Adaptor struct {
	*adaptors.DigitalPinsAdaptor
	*adaptors.PWMPinsAdaptor
	*adaptors.I2cBusAdaptor
	*adaptors.SpiBusAdaptor

	name  string
	sys   *system.Accesser
	mutex sync.Mutex
}

func NewAdaptor(opts ...interface{}) *Adaptor { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Name() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }

func (a *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) translateDigitalPin(id string) (string, int, error) {
	_ = "STUB: not implemented"
	return "", 0, nil
}

func (a *Adaptor) translatePWMPin(id string) (string, int, error) {
	_ = "STUB: not implemented"
	return "", 0, nil
}

func pwmPinInitializer(_ string, pin gobot.PWMPinner) error { _ = "STUB: not implemented"; return nil }
