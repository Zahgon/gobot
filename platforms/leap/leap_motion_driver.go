package leap

import (
	"io"

	"gobot.io/x/gobot/v2"
)

const (
	MessageEvent = "message"

	HandEvent = "hand"

	GestureEvent = "gesture"
)

type Driver struct {
	gobot.Eventer

	name       string
	connection gobot.Connection
	receive    func(ws io.ReadWriteCloser, msg *[]byte)
}

func NewDriver(a *Adaptor) *Driver { _ = "STUB: not implemented"; return nil }

//nolint:forcetypeassert // ok here

func (l *Driver) Name() string { _ = "STUB: not implemented"; return "" }

func (l *Driver) SetName(n string) { _ = "STUB: not implemented"; return }

func (l *Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (l *Driver) adaptor() *Adaptor {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // ok here
	return nil
}

func enableFeature(l *Driver, feature string) error { _ = "STUB: not implemented"; return nil }

func (l *Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (l *Driver) Halt() error { _ = "STUB: not implemented"; return nil }
