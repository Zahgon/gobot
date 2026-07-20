package system

import (
	"time"

	"gobot.io/x/gobot/v2"
)

type spiGpioConfig struct {
	pinProvider gobot.DigitalPinnerProvider
	sclkPinID   string
	ncsPinID    string
	sdoPinID    string
	sdiPinID    string
	debug       bool
}

type spiGpio struct {
	cfg spiGpioConfig

	tclk    time.Duration
	sclkPin gobot.DigitalPinner
	ncsPin  gobot.DigitalPinner
	sdoPin  gobot.DigitalPinner
	sdiPin  gobot.DigitalPinner
}

func newSpiGpio(cfg spiGpioConfig, maxSpeedHz int64) (*spiGpio, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *spiGpio) initializeTime(maxSpeedHz int64) { _ = "STUB: not implemented"; return }

func (s *spiGpio) TxRx(tx []byte, rx []byte) error { _ = "STUB: not implemented"; return nil }

func (s *spiGpio) Close() error { _ = "STUB: not implemented"; return nil }

func (cfg *spiGpioConfig) String() string { _ = "STUB: not implemented"; return "" }

func (s *spiGpio) transferByte(txByte uint8) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (s *spiGpio) initializeGpios() error { _ = "STUB: not implemented"; return nil }
