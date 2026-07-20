package ardrone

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

func (a *Driver) Land() { _ = "STUB: not implemented"; return }

func (a *Driver) Up(speed float64) { _ = "STUB: not implemented"; return }

func (a *Driver) Down(speed float64) { _ = "STUB: not implemented"; return }

func (a *Driver) Left(speed float64) { _ = "STUB: not implemented"; return }

func (a *Driver) Right(speed float64) { _ = "STUB: not implemented"; return }

func (a *Driver) Forward(speed float64) { _ = "STUB: not implemented"; return }

func (a *Driver) Backward(speed float64) { _ = "STUB: not implemented"; return }

func (a *Driver) Clockwise(speed float64) { _ = "STUB: not implemented"; return }

func (a *Driver) CounterClockwise(speed float64) { _ = "STUB: not implemented"; return }

func (a *Driver) Hover() { _ = "STUB: not implemented"; return }
