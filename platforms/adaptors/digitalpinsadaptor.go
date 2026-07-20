package adaptors

import (
	"sync"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/system"
)

type (
	digitalPinTranslator  func(pin string) (chip string, line int, err error)
	digitalPinInitializer func(gobot.DigitalPinner) error
)

type digitalPinsConfiguration struct {
	debug         bool
	initialize    digitalPinInitializer
	systemOptions []system.AccesserOptionApplier
	pinOptions    map[string][]func(gobot.DigitalPinOptioner) bool
}

type DigitalPinsAdaptor struct {
	sys            *system.Accesser
	digitalPinsCfg *digitalPinsConfiguration
	translate      digitalPinTranslator
	pins           map[string]gobot.DigitalPinner
	mutex          sync.Mutex
}

func NewDigitalPinsAdaptor(
	sys *system.Accesser,
	t digitalPinTranslator,
	opts ...DigitalPinsOptionApplier,
) *DigitalPinsAdaptor {
	_ = "STUB: not implemented"
	return nil
}

func WithDigitalPinDebug() digitalPinsDebugOption {
	_ = "STUB: not implemented"
	return *new(digitalPinsDebugOption)
}

func WithDigitalPinInitializer(pc digitalPinInitializer) digitalPinsInitializeOption {
	_ = "STUB: not implemented"
	return *new(digitalPinsInitializeOption)
}

func WithGpioCdevAccess() digitalPinsSystemSysfsOption {
	_ = "STUB: not implemented"
	return *new(digitalPinsSystemSysfsOption)
}

func WithGpioSysfsAccess() digitalPinsSystemSysfsOption {
	_ = "STUB: not implemented"
	return *new(digitalPinsSystemSysfsOption)
}

func WithGpiosActiveLow(pin string, otherPins ...string) digitalPinsActiveLowOption {
	_ = "STUB: not implemented"
	return *new(digitalPinsActiveLowOption)
}

func WithGpiosPullDown(pin string, otherPins ...string) digitalPinsPullDownOption {
	_ = "STUB: not implemented"
	return *new(digitalPinsPullDownOption)
}

func WithGpiosPullUp(pin string, otherPins ...string) digitalPinsPullUpOption {
	_ = "STUB: not implemented"
	return *new(digitalPinsPullUpOption)
}

func WithGpiosOpenDrain(pin string, otherPins ...string) digitalPinsOpenDrainOption {
	_ = "STUB: not implemented"
	return *new(digitalPinsOpenDrainOption)
}

func WithGpiosOpenSource(pin string, otherPins ...string) digitalPinsOpenSourceOption {
	_ = "STUB: not implemented"
	return *new(digitalPinsOpenSourceOption)
}

func WithGpioDebounce(pin string, period time.Duration) digitalPinsDebounceOption {
	_ = "STUB: not implemented"
	return *new(digitalPinsDebounceOption)
}

func WithGpioEventOnFallingEdge(pin string, handler func(lineOffset int, timestamp time.Duration, detectedEdge string,
	seqno uint32, lseqno uint32),
) digitalPinsEventOnFallingEdgeOption {
	_ = "STUB: not implemented"
	return *new(digitalPinsEventOnFallingEdgeOption)
}

func WithGpioEventOnRisingEdge(pin string, handler func(lineOffset int, timestamp time.Duration, detectedEdge string,
	seqno uint32, lseqno uint32),
) digitalPinsEventOnRisingEdgeOption {
	_ = "STUB: not implemented"
	return *new(digitalPinsEventOnRisingEdgeOption)
}

func WithGpioEventOnBothEdges(pin string, handler func(lineOffset int, timestamp time.Duration, detectedEdge string,
	seqno uint32, lseqno uint32),
) digitalPinsEventOnBothEdgesOption {
	_ = "STUB: not implemented"
	return *new(digitalPinsEventOnBothEdgesOption)
}

func WithGpioPollForEdgeDetection(
	pin string,
	pollInterval time.Duration,
	pollQuitChan chan struct{},
) digitalPinsPollForEdgeDetectionOption {
	_ = "STUB: not implemented"
	return *new(digitalPinsPollForEdgeDetectionOption)
}

func (a *DigitalPinsAdaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (a *DigitalPinsAdaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (a *DigitalPinsAdaptor) DigitalPin(id string) (gobot.DigitalPinner, error) {
	_ = "STUB: not implemented"
	return *new(gobot.DigitalPinner), nil
}

func (a *DigitalPinsAdaptor) DigitalRead(id string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (a *DigitalPinsAdaptor) DigitalWrite(id string, val byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (a *DigitalPinsAdaptor) digitalPin(
	id string,
	opts ...func(gobot.DigitalPinOptioner) bool,
) (gobot.DigitalPinner, error) {
	_ = "STUB: not implemented"
	return *new(gobot.DigitalPinner), nil
}

func (a *DigitalPinsAdaptor) debuglnf(format string, p ...interface{}) {
	_ = "STUB: not implemented"
	return
}
