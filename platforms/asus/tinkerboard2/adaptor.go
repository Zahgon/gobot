package tinkerboard2

import (
	"gobot.io/x/gobot/v2/platforms/asus/tinkerboard"
	"gobot.io/x/gobot/v2/system"
)

const (
	defaultI2cBusNumber = 7

	defaultSpiBusNumber  = 1
	defaultSpiChipNumber = 0
	defaultSpiMode       = 0
	defaultSpiBitsNumber = 8
	defaultSpiMaxSpeed   = 500000
)

type Tinkerboard2Adaptor struct {
	*tinkerboard.Adaptor

	sys *system.Accesser
}

func NewAdaptor(opts ...interface{}) *Tinkerboard2Adaptor { _ = "STUB: not implemented"; return nil }
