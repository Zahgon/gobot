package mqtt

import (
	"crypto/tls"
	"fmt"

	paho "github.com/eclipse/paho.mqtt.golang"
)

var ErrNilClient = fmt.Errorf("no MQTT client available")

type Message paho.Message

type Adaptor struct {
	name          string
	Host          string
	clientID      string
	username      string
	password      string
	useSSL        bool
	serverCert    string
	clientCert    string
	clientKey     string
	autoReconnect bool
	cleanSession  bool
	client        paho.Client
	qos           int
}

func NewAdaptor(host string, clientID string) *Adaptor { _ = "STUB: not implemented"; return nil }

func NewAdaptorWithAuth(host, clientID, username, password string) *Adaptor {
	_ = "STUB: not implemented"
	return nil
}

func (a *Adaptor) Name() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }

func (a *Adaptor) Port() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) AutoReconnect() bool { _ = "STUB: not implemented"; return false }

func (a *Adaptor) SetAutoReconnect(val bool) { _ = "STUB: not implemented"; return }

func (a *Adaptor) CleanSession() bool { _ = "STUB: not implemented"; return false }

func (a *Adaptor) SetCleanSession(val bool) { _ = "STUB: not implemented"; return }

func (a *Adaptor) UseSSL() bool { _ = "STUB: not implemented"; return false }

func (a *Adaptor) SetUseSSL(val bool) { _ = "STUB: not implemented"; return }

func (a *Adaptor) ServerCert() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) SetQoS(qos int) { _ = "STUB: not implemented"; return }

func (a *Adaptor) SetServerCert(val string) { _ = "STUB: not implemented"; return }

func (a *Adaptor) ClientCert() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) SetClientCert(val string) { _ = "STUB: not implemented"; return }

func (a *Adaptor) ClientKey() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) SetClientKey(val string) { _ = "STUB: not implemented"; return }

func (a *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Disconnect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Publish(topic string, message []byte) bool {
	_ = "STUB: not implemented"
	return false
}

func (a *Adaptor) PublishAndRetain(topic string, message []byte) bool {
	_ = "STUB: not implemented"
	return false
}

func (a *Adaptor) PublishWithQOS(topic string, qos int, message []byte) (paho.Token, error) {
	_ = "STUB: not implemented"
	return *new(paho.Token), nil
}

func (a *Adaptor) OnWithQOS(event string, qos int, f func(msg Message)) (paho.Token, error) {
	_ = "STUB: not implemented"
	return *new(paho.Token), nil
}

func (a *Adaptor) On(event string, f func(msg Message)) bool {
	_ = "STUB: not implemented"
	return false
}

func (a *Adaptor) createClientOptions() *paho.ClientOptions { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) newTLSConfig() *tls.Config { _ = "STUB: not implemented"; return nil }
