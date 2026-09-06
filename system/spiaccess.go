package system

import (
	"gobot.io/x/gobot/v2"
)

type periphioSpiAccess struct {
	fs filesystem
}

type gpioSpiAccess struct {
	cfg spiGpioConfig
}

func (psa *periphioSpiAccess) isType(accesserType spiBusAccesserType) bool {
	_ = "STUB: not implemented"
	return false
}

func (psa *periphioSpiAccess) isSupported() bool { _ = "STUB: not implemented"; return false }

func (*periphioSpiAccess) createDevice(
	busNum, chipNum, mode, bits int,
	maxSpeed int64,
) (gobot.SpiSystemDevicer, error) {
	_ = "STUB: not implemented"
	return *new(gobot.SpiSystemDevicer), nil
}

func (gsa *gpioSpiAccess) isType(accesserType spiBusAccesserType) bool {
	_ = "STUB: not implemented"
	return false
}

func (gsa *gpioSpiAccess) isSupported() bool { _ = "STUB: not implemented"; return false }

func (gsa *gpioSpiAccess) createDevice(
	busNum, chipNum, mode, bits int,
	maxSpeed int64,
) (gobot.SpiSystemDevicer, error) {
	_ = "STUB: not implemented"
	return *new(gobot.SpiSystemDevicer), nil
}
