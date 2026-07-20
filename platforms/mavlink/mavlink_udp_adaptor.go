package mavlink

import (
	"net"

	common "gobot.io/x/gobot/v2/platforms/mavlink/common"
)

type UDPConnection interface {
	Close() error
	ReadFromUDP(b []byte) (int, *net.UDPAddr, error)
	WriteTo(b []byte, a net.Addr) (int, error)
}

type UDPAdaptor struct {
	name string
	port string
	sock UDPConnection
}

var _ BaseAdaptor = (*UDPAdaptor)(nil)

func NewUDPAdaptor(port string) *UDPAdaptor { _ = "STUB: not implemented"; return nil }

func (m *UDPAdaptor) Name() string     { _ = "STUB: not implemented"; return "" }
func (m *UDPAdaptor) SetName(n string) { _ = "STUB: not implemented"; return }
func (m *UDPAdaptor) Port() string     { _ = "STUB: not implemented"; return "" }

func (m *UDPAdaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (m *UDPAdaptor) close() error { _ = "STUB: not implemented"; return nil }

func (m *UDPAdaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (m *UDPAdaptor) ReadMAVLinkPacket() (*common.MAVLinkPacket, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *UDPAdaptor) Write(b []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }
