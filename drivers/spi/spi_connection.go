package spi

import (
	"sync"

	"gobot.io/x/gobot/v2"
)

const (
	spiDebugByte  = false
	spiDebugBlock = false
)

type spiConnection struct {
	spiSystem gobot.SpiSystemDevicer
	mutex     sync.Mutex
}

func NewConnection(spiSystem gobot.SpiSystemDevicer) *spiConnection {
	_ = "STUB: not implemented"
	return nil
}

func (c *spiConnection) Close() error { _ = "STUB: not implemented"; return nil }

func (c *spiConnection) ReadCommandData(command []byte, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *spiConnection) ReadByteData(reg uint8) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *spiConnection) ReadBlockData(reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *spiConnection) WriteByte(val byte) error { _ = "STUB: not implemented"; return nil }

func (c *spiConnection) WriteByteData(reg byte, data byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *spiConnection) WriteBlockData(reg byte, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *spiConnection) WriteBytes(data []byte) error { _ = "STUB: not implemented"; return nil }

func (c *spiConnection) readAlignedBlockData(reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *spiConnection) writeBytes(data []byte) error { _ = "STUB: not implemented"; return nil }

func (c *spiConnection) txRxAndCheckReadLength(tx []byte, rx []byte) error {
	_ = "STUB: not implemented"
	return nil
}
