package adaptors

import (
	"sync"

	"gobot.io/x/gobot/v2/drivers/onewire"
	"gobot.io/x/gobot/v2/system"
)

type oneWireBusConfiguration struct {
	debug bool
}

type OneWireBusAdaptor struct {
	sys           *system.Accesser
	oneWireBusCfg *oneWireBusConfiguration
	mutex         *sync.Mutex
	connections   map[string]onewire.Connection
}

func NewOneWireBusAdaptor(sys *system.Accesser, opts ...OneWireBusOptionApplier) *OneWireBusAdaptor {
	_ = "STUB: not implemented"
	return nil
}

func WithOneWireDebug() oneWireBusDebugOption {
	_ = "STUB: not implemented"
	return *new(oneWireBusDebugOption)
}

func (a *OneWireBusAdaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (a *OneWireBusAdaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (a *OneWireBusAdaptor) GetOneWireConnection(familyCode byte, serialNumber uint64) (onewire.Connection, error) {
	_ = "STUB: not implemented"
	return *new(onewire.Connection), nil
}

func (a *OneWireBusAdaptor) debuglnf(format string, p ...interface{}) {
	_ = "STUB: not implemented"
	return
}
