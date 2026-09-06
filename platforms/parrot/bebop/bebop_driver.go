package bebop

import (
	"gobot.io/x/gobot/v2"
)

const (
	Flying = "flying"
)

type Driver struct {
	gobot.Eventer

	name       string
	connection gobot.Connection
}

func NewDriver(connection *Adaptor) *Driver { _ = "STUB: not implemented"; return nil }

func (a *Driver) Name() string { _ = "STUB: not implemented"; return "" }

func (a *Driver) SetName(n string) { _ = "STUB: not implemented"; return }

func (a *Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (a *Driver) adaptor() *Adaptor {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // ok here
	return nil
}

func (a *Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (a *Driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (a *Driver) TakeOff() { _ = "STUB: not implemented"; return }

func (a *Driver) Land() error { _ = "STUB: not implemented"; return nil }

func (a *Driver) Up(speed int) error { _ = "STUB: not implemented"; return nil }

func (a *Driver) Down(speed int) error { _ = "STUB: not implemented"; return nil }

func (a *Driver) Left(speed int) error { _ = "STUB: not implemented"; return nil }

func (a *Driver) Right(speed int) error { _ = "STUB: not implemented"; return nil }

func (a *Driver) Forward(speed int) error { _ = "STUB: not implemented"; return nil }

func (a *Driver) Backward(speed int) error { _ = "STUB: not implemented"; return nil }

func (a *Driver) Clockwise(speed int) error { _ = "STUB: not implemented"; return nil }

func (a *Driver) CounterClockwise(speed int) error { _ = "STUB: not implemented"; return nil }

func (a *Driver) Stop() error { _ = "STUB: not implemented"; return nil }

func (a *Driver) Video() chan []byte { _ = "STUB: not implemented"; return nil }

func (a *Driver) StartRecording() error { _ = "STUB: not implemented"; return nil }

func (a *Driver) StopRecording() error { _ = "STUB: not implemented"; return nil }

func (a *Driver) HullProtection(protect bool) error { _ = "STUB: not implemented"; return nil }

func (a *Driver) Outdoor(outdoor bool) error { _ = "STUB: not implemented"; return nil }

func (a *Driver) VideoEnable(enable bool) error { _ = "STUB: not implemented"; return nil }

func (a *Driver) VideoStreamMode(mode int8) error { _ = "STUB: not implemented"; return nil }
