package testutil

import (
	"sync"

	"gobot.io/x/gobot/v2"
)

var _ gobot.BLEConnector = (*bleTestClientAdaptor)(nil)

type bleTestClientAdaptor struct {
	name             string
	address          string
	mtx              sync.Mutex
	withoutResponses bool

	simulateConnectErr      bool
	simulateSubscribeErr    bool
	simulateDisconnectErr   bool
	readCharacteristicFunc  func(string) ([]byte, error)
	writeCharacteristicFunc func(string, []byte) error
	subscribeFunc           func([]byte)
	subscribeCharaUUID      string
}

func NewBleTestAdaptor() *bleTestClientAdaptor { _ = "STUB: not implemented"; return nil }

func (t *bleTestClientAdaptor) SubscribeCharaUUID() string { _ = "STUB: not implemented"; return "" }

func (t *bleTestClientAdaptor) SetReadCharacteristicTestFunc(f func(cUUID string) (data []byte, err error)) {
	_ = "STUB: not implemented"
	return
}

func (t *bleTestClientAdaptor) SetWriteCharacteristicTestFunc(f func(cUUID string, data []byte) error) {
	_ = "STUB: not implemented"
	return
}

func (t *bleTestClientAdaptor) SetSimulateConnectError(val bool) { _ = "STUB: not implemented"; return }

func (t *bleTestClientAdaptor) SetSimulateSubscribeError(val bool) {
	_ = "STUB: not implemented"
	return
}

func (t *bleTestClientAdaptor) SetSimulateDisconnectError(val bool) {
	_ = "STUB: not implemented"
	return
}

func (t *bleTestClientAdaptor) SendTestDataToSubscriber(data []byte) {
	_ = "STUB: not implemented"
	return
}

func (t *bleTestClientAdaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (t *bleTestClientAdaptor) Reconnect() error { _ = "STUB: not implemented"; return nil }

func (t *bleTestClientAdaptor) Disconnect() error { _ = "STUB: not implemented"; return nil }

func (t *bleTestClientAdaptor) Finalize() error           { _ = "STUB: not implemented"; return nil }
func (t *bleTestClientAdaptor) Name() string              { _ = "STUB: not implemented"; return "" }
func (t *bleTestClientAdaptor) SetName(n string)          { _ = "STUB: not implemented"; return }
func (t *bleTestClientAdaptor) Address() string           { _ = "STUB: not implemented"; return "" }
func (t *bleTestClientAdaptor) WithoutResponses(use bool) { _ = "STUB: not implemented"; return }

func (t *bleTestClientAdaptor) ReadCharacteristic(cUUID string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (t *bleTestClientAdaptor) WriteCharacteristic(cUUID string, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (t *bleTestClientAdaptor) Subscribe(cUUID string, f func(data []byte)) error {
	_ = "STUB: not implemented"
	return nil
}
