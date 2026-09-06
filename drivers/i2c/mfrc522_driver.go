package i2c

import (
	"gobot.io/x/gobot/v2/drivers/common/mfrc522"
)

const mfrc522DefaultAddress = 0x00

type MFRC522Driver struct {
	*Driver
	*mfrc522.MFRC522Common
}

func NewMFRC522Driver(c Connector, options ...func(Config)) *MFRC522Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MFRC522Driver) initialize() error { _ = "STUB: not implemented"; return nil }
