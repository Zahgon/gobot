package microbit

import (
	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/ble"
)

const (
	ledMatrixStateChara    = "e95d7b77251d470aa062fa1922dfa9a8"
	ledTextChara           = "e95d93ee251d470aa062fa1922dfa9a8"
	ledScrollingDelayChara = "e95d0d2d251d470aa062fa1922dfa9a8"
)

type LEDDriver struct {
	*ble.Driver
	gobot.Eventer
}

func NewLEDDriver(a gobot.BLEConnector, opts ...ble.OptionApplier) *LEDDriver {
	_ = "STUB: not implemented"
	return nil
}

func (b *LEDDriver) ReadMatrix() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (b *LEDDriver) WriteMatrix(data []byte) error { _ = "STUB: not implemented"; return nil }

func (b *LEDDriver) WriteText(msg string) error { _ = "STUB: not implemented"; return nil }

func (b *LEDDriver) ReadScrollingDelay() (uint16, error) { _ = "STUB: not implemented"; return 0, nil }

func (b *LEDDriver) WriteScrollingDelay(delay uint16) error { _ = "STUB: not implemented"; return nil }

func (b *LEDDriver) Blank() error { _ = "STUB: not implemented"; return nil }

func (b *LEDDriver) Solid() error { _ = "STUB: not implemented"; return nil }

func (b *LEDDriver) UpRightArrow() error { _ = "STUB: not implemented"; return nil }

func (b *LEDDriver) UpLeftArrow() error { _ = "STUB: not implemented"; return nil }

func (b *LEDDriver) DownRightArrow() error { _ = "STUB: not implemented"; return nil }

func (b *LEDDriver) DownLeftArrow() error { _ = "STUB: not implemented"; return nil }

func (b *LEDDriver) Dimond() error { _ = "STUB: not implemented"; return nil }

func (b *LEDDriver) Smile() error { _ = "STUB: not implemented"; return nil }

func (b *LEDDriver) Wink() error { _ = "STUB: not implemented"; return nil }
