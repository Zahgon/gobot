package microbit

import (
	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/ble"
)

const (
	temperatureChara = "e95d9250251d470aa062fa1922dfa9a8"

	TemperatureEvent = "temperature"
)

type TemperatureDriver struct {
	*ble.Driver
	gobot.Eventer
}

func NewTemperatureDriver(a gobot.BLEConnector, opts ...ble.OptionApplier) *TemperatureDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *TemperatureDriver) initialize() error { _ = "STUB: not implemented"; return nil }
