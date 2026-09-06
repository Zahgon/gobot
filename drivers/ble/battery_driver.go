package ble

import (
	"gobot.io/x/gobot/v2"
)

const batteryCharaShort = "2a19"

type BatteryDriver struct {
	*Driver
	gobot.Eventer
}

func NewBatteryDriver(a gobot.BLEConnector, opts ...OptionApplier) *BatteryDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *BatteryDriver) GetBatteryLevel() (uint8, error) { _ = "STUB: not implemented"; return 0, nil }
