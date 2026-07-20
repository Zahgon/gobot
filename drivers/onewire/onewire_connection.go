package onewire

import (
	"sync"

	"gobot.io/x/gobot/v2"
)

type onewireConnection struct {
	onewireSystem gobot.OneWireSystemDevicer
	mutex         *sync.Mutex
}

func NewConnection(onewireSystem gobot.OneWireSystemDevicer) *onewireConnection {
	_ = "STUB: not implemented"
	return nil
}

func (d *onewireConnection) ID() string { _ = "STUB: not implemented"; return "" }

func (c *onewireConnection) ReadData(command string, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *onewireConnection) WriteData(command string, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *onewireConnection) ReadInteger(command string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *onewireConnection) WriteInteger(command string, val int) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *onewireConnection) Close() error { _ = "STUB: not implemented"; return nil }
