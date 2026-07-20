package microbit

import (
	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/ble"
)

const (
	magnetometerChara = "e95dfb11251d470aa062fa1922dfa9a8"

	MagnetometerEvent = "magnetometer"
)

type MagnetometerDriver struct {
	*ble.Driver
	gobot.Eventer
}

type MagnetometerData struct {
	X float32
	Y float32
	Z float32
}

func NewMagnetometerDriver(a gobot.BLEConnector, opts ...ble.OptionApplier) *MagnetometerDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MagnetometerDriver) initialize() error { _ = "STUB: not implemented"; return nil }
