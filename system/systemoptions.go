package system

import (
	"gobot.io/x/gobot/v2"
)

type AccesserOptionApplier interface {
	apply(cfg *accesserConfiguration)
}

type systemAccesserDebugOption bool

type systemDigitalPinDebugOption bool

type systemSpiDebugOption bool

type systemUseDigitalPinSysfsOption bool

type systemUseSpiGpioOption spiGpioConfig

func WithSystemAccesserDebug() systemAccesserDebugOption {
	_ = "STUB: not implemented"
	return *new(systemAccesserDebugOption)
}

func WithDigitalPinDebug() systemDigitalPinDebugOption {
	_ = "STUB: not implemented"
	return *new(systemDigitalPinDebugOption)
}

func WithSpiDebug() systemSpiDebugOption {
	_ = "STUB: not implemented"
	return *new(systemSpiDebugOption)
}

func WithDigitalPinSysfsAccess() systemUseDigitalPinSysfsOption {
	_ = "STUB: not implemented"
	return *new(systemUseDigitalPinSysfsOption)
}

func WithDigitalPinCdevAccess() systemUseDigitalPinSysfsOption {
	_ = "STUB: not implemented"
	return *new(systemUseDigitalPinSysfsOption)
}

func WithSpiGpioAccess(p gobot.DigitalPinnerProvider, sclkPin, ncsPin, sdoPin, sdiPin string) systemUseSpiGpioOption {
	_ = "STUB: not implemented"
	return *new(systemUseSpiGpioOption)
}

func (o systemAccesserDebugOption) String() string { _ = "STUB: not implemented"; return "" }

func (o systemDigitalPinDebugOption) String() string { _ = "STUB: not implemented"; return "" }

func (o systemSpiDebugOption) String() string { _ = "STUB: not implemented"; return "" }

func (o systemUseDigitalPinSysfsOption) String() string { _ = "STUB: not implemented"; return "" }

func (o systemUseSpiGpioOption) String() string { _ = "STUB: not implemented"; return "" }

func (o systemAccesserDebugOption) apply(cfg *accesserConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o systemDigitalPinDebugOption) apply(cfg *accesserConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o systemSpiDebugOption) apply(cfg *accesserConfiguration) { _ = "STUB: not implemented"; return }

func (o systemUseDigitalPinSysfsOption) apply(cfg *accesserConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o systemUseSpiGpioOption) apply(cfg *accesserConfiguration) {
	_ = "STUB: not implemented"
	return
}
