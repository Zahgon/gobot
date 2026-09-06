package audio

import (
	"time"

	"gobot.io/x/gobot/v2"
)

type Driver struct {
	gobot.Eventer
	gobot.Commander

	name       string
	connection gobot.Connection
	interval   time.Duration
	halt       chan bool
	filename   string
}

func NewDriver(a *Adaptor, filename string) *Driver { _ = "STUB: not implemented"; return nil }

func (d *Driver) Name() string { _ = "STUB: not implemented"; return "" }

func (d *Driver) SetName(n string) { _ = "STUB: not implemented"; return }

func (d *Driver) Filename() string { _ = "STUB: not implemented"; return "" }

func (d *Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (d *Driver) Sound(fileName string) []error {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // ok here
	return nil
}

func (d *Driver) Play() []error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Halt() error { _ = "STUB: not implemented"; return nil }
