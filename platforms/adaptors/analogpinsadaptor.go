package adaptors

import (
	"sync"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/system"
)

type analogPinTranslator func(pin string) (path string, w bool, readBufLen uint16, err error)

type analogPinsConfiguration struct {
	debug bool
}

type AnalogPinsAdaptor struct {
	sys           *system.Accesser
	analogPinsCfg *analogPinsConfiguration
	translate     analogPinTranslator
	pins          map[string]gobot.AnalogPinner
	mutex         sync.Mutex
}

func NewAnalogPinsAdaptor(
	sys *system.Accesser,
	t analogPinTranslator,
	opts ...AnalogPinsOptionApplier,
) *AnalogPinsAdaptor {
	_ = "STUB: not implemented"
	return nil
}

func WithAnalogPinDebug() analogPinsDebugOption {
	_ = "STUB: not implemented"
	return *new(analogPinsDebugOption)
}

func (a *AnalogPinsAdaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (a *AnalogPinsAdaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (a *AnalogPinsAdaptor) AnalogRead(id string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (a *AnalogPinsAdaptor) AnalogWrite(id string, val int) error {
	_ = "STUB: not implemented"
	return nil
}

func (a *AnalogPinsAdaptor) analogPin(id string) (gobot.AnalogPinner, error) {
	_ = "STUB: not implemented"
	return *new(gobot.AnalogPinner), nil
}

func (a *AnalogPinsAdaptor) debuglnf(format string, p ...interface{}) {
	_ = "STUB: not implemented"
	return
}
