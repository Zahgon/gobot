package system

import (
	xspi "periph.io/x/conn/v3/spi"
)

type spiPeriphIo struct {
	port xspi.PortCloser
	dev  xspi.Conn
}

func newSpiPeriphIo(busNum, chipNum, mode, bits int, maxSpeed int64) (*spiPeriphIo, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *spiPeriphIo) TxRx(tx []byte, rx []byte) error { _ = "STUB: not implemented"; return nil }

func (c *spiPeriphIo) Close() error { _ = "STUB: not implemented"; return nil }
