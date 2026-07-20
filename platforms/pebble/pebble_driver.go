package pebble

import (
	"gobot.io/x/gobot/v2"
)

type Driver struct {
	gobot.Commander
	gobot.Eventer

	name       string
	connection gobot.Connection
	Messages   []string
}

func NewDriver(adaptor *Adaptor) *Driver { _ = "STUB: not implemented"; return nil }

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

func (d *Driver) Name() string     { _ = "STUB: not implemented"; return "" }
func (d *Driver) SetName(n string) { _ = "STUB: not implemented"; return }
func (d *Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (d *Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) PublishEvent(name string, data string) { _ = "STUB: not implemented"; return }

func (d *Driver) SendNotification(message string) string { _ = "STUB: not implemented"; return "" }

func (d *Driver) PendingMessage() string { _ = "STUB: not implemented"; return "" }
