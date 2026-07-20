package adaptors

import (
	"time"
)

type DigitalPinsOptionApplier interface {
	apply(cfg *digitalPinsConfiguration)
}

type digitalPinsDebugOption bool

type digitalPinsInitializeOption digitalPinInitializer

type digitalPinsSystemSysfsOption bool

type digitalPinsActiveLowOption []string

type digitalPinsPullDownOption []string

type digitalPinsPullUpOption []string

type digitalPinsOpenDrainOption []string

type digitalPinsOpenSourceOption []string

type digitalPinsDebounceOption struct {
	id     string
	period time.Duration
}

type digitalPinsEventOnFallingEdgeOption struct {
	id      string
	handler func(int, time.Duration, string, uint32, uint32)
}

type digitalPinsEventOnRisingEdgeOption struct {
	id      string
	handler func(int, time.Duration, string, uint32, uint32)
}

type digitalPinsEventOnBothEdgesOption struct {
	id      string
	handler func(int, time.Duration, string, uint32, uint32)
}

type digitalPinsPollForEdgeDetectionOption struct {
	id           string
	pollInterval time.Duration
	pollQuitChan chan struct{}
}

func (o digitalPinsDebugOption) String() string { _ = "STUB: not implemented"; return "" }

func (o digitalPinsInitializeOption) String() string { _ = "STUB: not implemented"; return "" }

func (o digitalPinsSystemSysfsOption) String() string { _ = "STUB: not implemented"; return "" }

func (o digitalPinsActiveLowOption) String() string { _ = "STUB: not implemented"; return "" }

func (o digitalPinsPullDownOption) String() string { _ = "STUB: not implemented"; return "" }

func (o digitalPinsPullUpOption) String() string { _ = "STUB: not implemented"; return "" }

func (o digitalPinsOpenDrainOption) String() string { _ = "STUB: not implemented"; return "" }

func (o digitalPinsOpenSourceOption) String() string { _ = "STUB: not implemented"; return "" }

func (o digitalPinsDebounceOption) String() string { _ = "STUB: not implemented"; return "" }

func (o digitalPinsEventOnFallingEdgeOption) String() string { _ = "STUB: not implemented"; return "" }

func (o digitalPinsEventOnRisingEdgeOption) String() string { _ = "STUB: not implemented"; return "" }

func (o digitalPinsEventOnBothEdgesOption) String() string { _ = "STUB: not implemented"; return "" }

func (o digitalPinsPollForEdgeDetectionOption) String() string {
	_ = "STUB: not implemented"
	return ""
}

func (o digitalPinsDebugOption) apply(cfg *digitalPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o digitalPinsInitializeOption) apply(cfg *digitalPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o digitalPinsSystemSysfsOption) apply(cfg *digitalPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o digitalPinsActiveLowOption) apply(cfg *digitalPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o digitalPinsPullDownOption) apply(cfg *digitalPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o digitalPinsPullUpOption) apply(cfg *digitalPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o digitalPinsOpenDrainOption) apply(cfg *digitalPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o digitalPinsOpenSourceOption) apply(cfg *digitalPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o digitalPinsDebounceOption) apply(cfg *digitalPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o digitalPinsEventOnFallingEdgeOption) apply(cfg *digitalPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o digitalPinsEventOnRisingEdgeOption) apply(cfg *digitalPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o digitalPinsEventOnBothEdgesOption) apply(cfg *digitalPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o digitalPinsPollForEdgeDetectionOption) apply(cfg *digitalPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}
