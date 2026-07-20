package megapi

import (
	"sync"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/serial"
)

var _ gobot.Driver = (*MotorDriver)(nil)

type megapiMotorSerialAdaptor interface {
	gobot.Adaptor
	serial.SerialWriter
}

type MotorDriver struct {
	*serial.Driver

	port              byte
	halted            bool
	writeBytesChannel chan []byte
	finalizeChannel   chan struct{}
	syncRoot          *sync.Mutex
}

func NewMotorDriver(a megapiMotorSerialAdaptor, port byte, opts ...serial.OptionApplier) *MotorDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MotorDriver) Speed(speed int16) error { _ = "STUB: not implemented"; return nil }

func (d *MotorDriver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *MotorDriver) shutdown() error { _ = "STUB: not implemented"; return nil }

func (d *MotorDriver) speedHelper(speed int16) error { _ = "STUB: not implemented"; return nil }

func (d *MotorDriver) sendSpeed(speed int16) error { _ = "STUB: not implemented"; return nil }

func (d *MotorDriver) adaptor() megapiMotorSerialAdaptor {
	_ = "STUB: not implemented"
	return *new(megapiMotorSerialAdaptor)
}
