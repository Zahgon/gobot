package nats

import (
	"github.com/nats-io/nats.go"
)

type Adaptor struct {
	name     string
	Host     string
	clientID int
	username string
	password string
	client   *nats.Conn
	connect  func() (*nats.Conn, error)
}

type Message *nats.Msg

func NewAdaptor(host string, clientID int, options ...nats.Option) *Adaptor {
	_ = "STUB: not implemented"
	return nil
}

func NewAdaptorWithAuth(host string, clientID int, username string, password string, options ...nats.Option) *Adaptor {
	_ = "STUB: not implemented"
	return nil
}

func processHostString(host string) (string, error) { _ = "STUB: not implemented"; return "", nil }

func (a *Adaptor) Name() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }

func (a *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Disconnect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Publish(topic string, message []byte) bool {
	_ = "STUB: not implemented"
	return false
}

func (a *Adaptor) On(event string, f func(msg Message)) bool {
	_ = "STUB: not implemented"
	return false
}
