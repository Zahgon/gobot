package system

import (
	"gobot.io/x/gobot/v2"
)

type MockSpiAccess struct {
	underlyingSpiAccess spiAccesser
	CreateError         bool
	busNum              int
	chipNum             int
	mode                int
	bits                int
	maxSpeed            int64
	sysdev              *spiMock
}

func newMockSpiAccess(underlyingSpiAccess spiAccesser) *MockSpiAccess {
	_ = "STUB: not implemented"
	return nil
}

func (spi *MockSpiAccess) createDevice(
	busNum, chipNum, mode, bits int,
	maxSpeed int64,
) (gobot.SpiSystemDevicer, error) {
	_ = "STUB: not implemented"
	return *new(gobot.SpiSystemDevicer), nil
}

func (spi *MockSpiAccess) isType(accesserType spiBusAccesserType) bool {
	_ = "STUB: not implemented"
	return false
}

func (*MockSpiAccess) isSupported() bool { _ = "STUB: not implemented"; return false }

func (spi *MockSpiAccess) SetReadError(val bool) { _ = "STUB: not implemented"; return }

func (spi *MockSpiAccess) SetWriteError(val bool) { _ = "STUB: not implemented"; return }

func (spi *MockSpiAccess) SetCloseError(val bool) { _ = "STUB: not implemented"; return }

func (spi *MockSpiAccess) SetSimRead(data []byte) { _ = "STUB: not implemented"; return }

func (spi *MockSpiAccess) Written() []byte { _ = "STUB: not implemented"; return nil }

func (spi *MockSpiAccess) Reset() { _ = "STUB: not implemented"; return }

type spiMock struct {
	id          string
	simReadErr  bool
	simWriteErr bool
	simCloseErr bool
	written     []byte
	simRead     []byte
}

func newSpiMock(busNum, chipNum, mode, bits int, maxSpeed int64) *spiMock {
	_ = "STUB: not implemented"
	return nil
}

func (c *spiMock) Close() error { _ = "STUB: not implemented"; return nil }

func (c *spiMock) TxRx(tx []byte, rx []byte) error { _ = "STUB: not implemented"; return nil }
