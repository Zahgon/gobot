package microbit

import (
	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/ble"
)

const (
	buttonAChara = "e95dda90251d470aa062fa1922dfa9a8"
	buttonBChara = "e95dda91251d470aa062fa1922dfa9a8"

	ButtonAEvent = "buttonA"
	ButtonBEvent = "buttonB"
)

type ButtonDriver struct {
	*ble.Driver
	gobot.Eventer
}

func NewButtonDriver(a gobot.BLEConnector, opts ...ble.OptionApplier) *ButtonDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *ButtonDriver) initialize() error { _ = "STUB: not implemented"; return nil }
