package adaptors

import (
	"sync"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/i2c"
	"gobot.io/x/gobot/v2/system"
)

type i2cBusNumberValidator func(busNumber int) error

type i2cBusConfiguration struct {
	debug bool
}

type I2cBusAdaptor struct {
	sys              *system.Accesser
	i2cBusCfg        *i2cBusConfiguration
	validateNumber   i2cBusNumberValidator
	defaultBusNumber int
	mutex            sync.Mutex
	buses            map[int]gobot.I2cSystemDevicer
}

func NewI2cBusAdaptor(
	sys *system.Accesser,
	v i2cBusNumberValidator,
	defaultBusNr int,
	opts ...I2CBusOptionApplier,
) *I2cBusAdaptor {
	_ = "STUB: not implemented"
	return nil
}

func WithI2cDebug() i2cBusDebugOption { _ = "STUB: not implemented"; return *new(i2cBusDebugOption) }

func (a *I2cBusAdaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (a *I2cBusAdaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (a *I2cBusAdaptor) GetI2cConnection(address int, busNum int) (i2c.Connection, error) {
	_ = "STUB: not implemented"
	return *new(i2c.Connection), nil
}

func (a *I2cBusAdaptor) DefaultI2cBus() int { _ = "STUB: not implemented"; return 0 }

func (a *I2cBusAdaptor) debuglnf(format string, p ...interface{}) {
	_ = "STUB: not implemented"
	return
}
