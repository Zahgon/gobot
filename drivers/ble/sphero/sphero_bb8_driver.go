package sphero

import (
	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/ble"
	"gobot.io/x/gobot/v2/drivers/common/spherocommon"
)

type BB8Driver struct {
	*OllieDriver
}

func NewBB8Driver(a gobot.BLEConnector, opts ...ble.OptionApplier) *BB8Driver {
	_ = "STUB: not implemented"
	return nil
}

func bb8DefaultCollisionConfig() spherocommon.CollisionConfig {
	_ = "STUB: not implemented"
	return *new(spherocommon.CollisionConfig)
}
