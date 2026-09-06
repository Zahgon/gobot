package mavlink

import (
	"io"

	"gobot.io/x/gobot/v2"
	common "gobot.io/x/gobot/v2/platforms/mavlink/common"
)

type BaseAdaptor interface {
	gobot.Connection

	io.Writer
	ReadMAVLinkPacket() (*common.MAVLinkPacket, error)
}

type Adaptor struct {
	name    string
	port    string
	sp      io.ReadWriteCloser
	connect func(string) (io.ReadWriteCloser, error)
}

func NewAdaptor(port string) *Adaptor { _ = "STUB: not implemented"; return nil }

func (m *Adaptor) Name() string     { _ = "STUB: not implemented"; return "" }
func (m *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }
func (m *Adaptor) Port() string     { _ = "STUB: not implemented"; return "" }

func (m *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (m *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (m *Adaptor) ReadMAVLinkPacket() (*common.MAVLinkPacket, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Adaptor) Write(b []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }
