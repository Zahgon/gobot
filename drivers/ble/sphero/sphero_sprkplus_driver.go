package sphero

import (
	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/ble"
	"gobot.io/x/gobot/v2/drivers/common/spherocommon"
)

type SPRKPlusDriver struct {
	*OllieDriver
}

func NewSPRKPlusDriver(a gobot.BLEConnector, opts ...ble.OptionApplier) *SPRKPlusDriver {
	_ = "STUB: not implemented"
	return nil
}

func sprkplusDefaultCollisionConfig() spherocommon.CollisionConfig {
	_ = "STUB: not implemented"
	return *new(spherocommon.CollisionConfig)
}
