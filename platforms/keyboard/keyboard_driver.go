package keyboard

import (
	"os"

	"gobot.io/x/gobot/v2"
)

const (
	Key = "key"
)

type Driver struct {
	gobot.Eventer

	name    string
	connect func(*Driver) error
	listen  func(*Driver)
	stdin   *os.File
}

func NewDriver() *Driver { _ = "STUB: not implemented"; return nil }

func (k *Driver) Name() string { _ = "STUB: not implemented"; return "" }

func (k *Driver) SetName(n string) { _ = "STUB: not implemented"; return }

func (k *Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (k *Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (k *Driver) Halt() error { _ = "STUB: not implemented"; return nil }
