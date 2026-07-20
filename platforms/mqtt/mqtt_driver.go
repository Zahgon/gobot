package mqtt

import "gobot.io/x/gobot/v2"

const (
	Data = "data"

	Error = "error"
)

type Driver struct {
	gobot.Eventer
	gobot.Commander

	name       string
	topic      string
	connection gobot.Connection
}

func NewDriver(a *Adaptor, topic string) *Driver { _ = "STUB: not implemented"; return nil }

func (m *Driver) Name() string { _ = "STUB: not implemented"; return "" }

func (m *Driver) SetName(name string) { _ = "STUB: not implemented"; return }

func (m *Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (m *Driver) adaptor() *Adaptor {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // ok here
	return nil
}

func (m *Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (m *Driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (m *Driver) Topic() string { _ = "STUB: not implemented"; return "" }

func (m *Driver) SetTopic(topic string) { _ = "STUB: not implemented"; return }

func (m *Driver) Publish(data interface{}) bool {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // ok here
	return false
}

func (m *Driver) On(n string, f func(msg interface{})) error { _ = "STUB: not implemented"; return nil }
