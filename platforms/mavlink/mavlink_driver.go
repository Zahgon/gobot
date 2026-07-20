package mavlink

import (
	"time"

	"gobot.io/x/gobot/v2"
	common "gobot.io/x/gobot/v2/platforms/mavlink/common"
)

const (
	PacketEvent = "packet"

	MessageEvent = "message"

	ErrorIOEvent = "errorIO"

	ErrorMAVLinkEvent = "errorMAVLink"
)

type Driver struct {
	gobot.Eventer

	name       string
	connection gobot.Connection
	interval   time.Duration
}

type MavlinkInterface interface{}

func NewDriver(a BaseAdaptor, v ...time.Duration) *Driver { _ = "STUB: not implemented"; return nil }

func (m *Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}
func (m *Driver) Name() string     { _ = "STUB: not implemented"; return "" }
func (m *Driver) SetName(n string) { _ = "STUB: not implemented"; return }

func (m *Driver) adaptor() BaseAdaptor {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // ok here
	return *new(BaseAdaptor)
}

func (m *Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (m *Driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (m *Driver) SendPacket(packet *common.MAVLinkPacket) error {
	_ = "STUB: not implemented"
	return nil
}
