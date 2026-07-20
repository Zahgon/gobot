package spi

import (
	"gobot.io/x/gobot/v2/drivers/common/mfrc522"
)

type MFRC522Driver struct {
	*Driver
	*mfrc522.MFRC522Common
}

func NewMFRC522Driver(a Connector, options ...func(Config)) *MFRC522Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MFRC522Driver) initialize() error { _ = "STUB: not implemented"; return nil }

type conWrapper struct {
	origCon Connection
}

func (w *conWrapper) ReadByteData(reg uint8) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (w *conWrapper) WriteByteData(reg uint8, val uint8) error {
	_ = "STUB: not implemented"
	return nil
}
