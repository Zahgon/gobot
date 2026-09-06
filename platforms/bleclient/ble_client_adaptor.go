package bleclient

import (
	"sync"
	"time"
)

type configuration struct {
	scanTimeout                     time.Duration
	sleepAfterDisconnect            time.Duration
	dropCharacteristicsOnDisconnect bool
	debug                           bool
}

type Adaptor struct {
	name       string
	identifier string
	cfg        *configuration

	btAdpt          *btAdapter
	btDevice        *btDevice
	characteristics map[string]bluetoothExtCharacteristicer

	connected bool
	rssi      int

	btAdptCreator btAdptCreatorFunc
	mutex         *sync.Mutex
}

func NewAdaptor(identifier string, opts ...optionApplier) *Adaptor {
	_ = "STUB: not implemented"
	return nil
}

func WithDebug() debugOption { _ = "STUB: not implemented"; return *new(debugOption) }

func WithDropCharacteristicsOnDisconnect() dropCharacteristicsOnDisconnect {
	_ = "STUB: not implemented"
	return *new(dropCharacteristicsOnDisconnect)
}

func WithScanTimeout(timeout time.Duration) scanTimeoutOption {
	_ = "STUB: not implemented"
	return *new(scanTimeoutOption)
}

func WithSleepAfterDisconnect(sleep time.Duration) sleepAfterDisconnectOption {
	_ = "STUB: not implemented"
	return *new(sleepAfterDisconnectOption)
}

func (a *Adaptor) Name() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }

func (a *Adaptor) Address() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) RSSI() int { _ = "STUB: not implemented"; return 0 }

func (a *Adaptor) WithoutResponses(bool) { _ = "STUB: not implemented"; return }

func (a *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Reconnect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Disconnect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) ReadCharacteristic(cUUID string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (a *Adaptor) WriteCharacteristic(cUUID string, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (a *Adaptor) Subscribe(cUUID string, f func(data []byte)) error {
	_ = "STUB: not implemented"
	return nil
}

func (a *Adaptor) Unsubscribe(cUUID string) error { _ = "STUB: not implemented"; return nil }
