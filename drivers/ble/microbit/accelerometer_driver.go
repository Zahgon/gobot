package microbit

import (
	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/ble"
)

const (
	accelerometerChara = "e95dca4b251d470aa062fa1922dfa9a8"

	AccelerometerEvent = "accelerometer"
)

type AccelerometerDriver struct {
	*ble.Driver
	gobot.Eventer
}

type AccelerometerData struct {
	X float32
	Y float32
	Z float32
}

func NewAccelerometerDriver(a gobot.BLEConnector, opts ...ble.OptionApplier) *AccelerometerDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *AccelerometerDriver) initialize() error { _ = "STUB: not implemented"; return nil }
