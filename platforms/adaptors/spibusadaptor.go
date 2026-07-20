package adaptors

import (
	"sync"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/spi"
	"gobot.io/x/gobot/v2/system"
)

type spiBusNumberValidator func(busNumber int) error

type spiBusConfiguration struct {
	debug                 bool
	spiGpioPinnerProvider gobot.DigitalPinnerProvider
	systemOptions         []system.AccesserOptionApplier
}

type SpiBusAdaptor struct {
	sys               *system.Accesser
	validateBusNumber spiBusNumberValidator
	defaultBusNumber  int
	defaultChipNumber int
	defaultMode       int
	defaultBitCount   int
	defaultMaxSpeed   int64
	spiBusCfg         *spiBusConfiguration
	mutex             sync.Mutex
	connections       map[string]spi.Connection
}

func NewSpiBusAdaptor(
	sys *system.Accesser,
	v spiBusNumberValidator,
	busNum, chipNum, mode, bits int,
	maxSpeed int64,
	spiGpioPinnerProvider gobot.DigitalPinnerProvider,
	opts ...SpiBusOptionApplier,
) *SpiBusAdaptor {
	_ = "STUB: not implemented"
	return nil
}

func WithSpiDebug() spiBusDebugOption { _ = "STUB: not implemented"; return *new(spiBusDebugOption) }

func WithSpiGpioAccess(sclkPin, ncsPin, sdoPin, sdiPin string) spiBusDigitalPinsForSystemSpiOption {
	_ = "STUB: not implemented"
	return *new(spiBusDigitalPinsForSystemSpiOption)
}

func (a *SpiBusAdaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (a *SpiBusAdaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (a *SpiBusAdaptor) GetSpiConnection(busNum, chipNum, mode, bits int, maxSpeed int64) (spi.Connection, error) {
	_ = "STUB: not implemented"
	return *new(spi.Connection), nil
}

func (a *SpiBusAdaptor) SpiDefaultBusNumber() int { _ = "STUB: not implemented"; return 0 }

func (a *SpiBusAdaptor) SpiDefaultChipNumber() int { _ = "STUB: not implemented"; return 0 }

func (a *SpiBusAdaptor) SpiDefaultMode() int { _ = "STUB: not implemented"; return 0 }

func (a *SpiBusAdaptor) SpiDefaultBitCount() int { _ = "STUB: not implemented"; return 0 }

func (a *SpiBusAdaptor) SpiDefaultMaxSpeed() int64 { _ = "STUB: not implemented"; return 0 }

func (a *SpiBusAdaptor) debuglnf(format string, p ...interface{}) {
	_ = "STUB: not implemented"
	return
}
