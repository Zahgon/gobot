package system

import (
	"time"

	"gobot.io/x/gobot/v2"
)

const (
	IN = "in"

	OUT = "out"

	HIGH = 1

	LOW = 0
)

const (
	digitalPinBiasDefault  = 0
	digitalPinBiasDisable  = 1
	digitalPinBiasPullDown = 2
	digitalPinBiasPullUp   = 3

	digitalPinDrivePushPull   = 0
	digitalPinDriveOpenDrain  = 1
	digitalPinDriveOpenSource = 2

	digitalPinEventNone          = 0
	digitalPinEventOnFallingEdge = 1
	digitalPinEventOnRisingEdge  = 2
	digitalPinEventOnBothEdges   = 3
)

const (
	DigitalPinEventRisingEdge = "rising edge"

	DigitalPinEventFallingEdge = "falling edge"
)

type digitalPinConfig struct {
	label            string
	direction        string
	outInitialState  int
	activeLow        bool
	bias             int
	drive            int
	debouncePeriod   time.Duration
	edge             int
	edgeEventHandler func(lineOffset int, timestamp time.Duration, detectedEdge string, seqno uint32, lseqno uint32)
	pollInterval     time.Duration
	pollQuitChan     chan struct{}
}

func newDigitalPinConfig(label string, options ...func(gobot.DigitalPinOptioner) bool) *digitalPinConfig {
	_ = "STUB: not implemented"
	return nil
}

func WithPinLabel(label string) func(gobot.DigitalPinOptioner) bool {
	_ = "STUB: not implemented"
	return nil
}

func WithPinDirectionOutput(initial int) func(gobot.DigitalPinOptioner) bool {
	_ = "STUB: not implemented"
	return nil
}

func WithPinDirectionInput() func(gobot.DigitalPinOptioner) bool {
	_ = "STUB: not implemented"
	return nil
}

func WithPinActiveLow() func(gobot.DigitalPinOptioner) bool { _ = "STUB: not implemented"; return nil }

func WithPinPullDown() func(gobot.DigitalPinOptioner) bool { _ = "STUB: not implemented"; return nil }

func WithPinPullUp() func(gobot.DigitalPinOptioner) bool { _ = "STUB: not implemented"; return nil }

func WithPinOpenDrain() func(gobot.DigitalPinOptioner) bool { _ = "STUB: not implemented"; return nil }

func WithPinOpenSource() func(gobot.DigitalPinOptioner) bool { _ = "STUB: not implemented"; return nil }

func WithPinDebounce(period time.Duration) func(gobot.DigitalPinOptioner) bool {
	_ = "STUB: not implemented"
	return nil
}

func WithPinEventOnFallingEdge(handler func(lineOffset int, timestamp time.Duration, detectedEdge string, seqno uint32,
	lseqno uint32),
) func(gobot.DigitalPinOptioner) bool {
	_ = "STUB: not implemented"
	return nil
}

func WithPinEventOnRisingEdge(handler func(lineOffset int, timestamp time.Duration, detectedEdge string, seqno uint32,
	lseqno uint32),
) func(gobot.DigitalPinOptioner) bool {
	_ = "STUB: not implemented"
	return nil
}

func WithPinEventOnBothEdges(handler func(lineOffset int, timestamp time.Duration, detectedEdge string, seqno uint32,
	lseqno uint32),
) func(gobot.DigitalPinOptioner) bool {
	_ = "STUB: not implemented"
	return nil
}

func WithPinPollForEdgeDetection(
	pollInterval time.Duration,
	pollQuitChan chan struct{},
) func(gobot.DigitalPinOptioner) bool {
	_ = "STUB: not implemented"
	return nil
}

func (d *digitalPinConfig) SetLabel(label string) bool { _ = "STUB: not implemented"; return false }

func (d *digitalPinConfig) SetDirectionOutput(initial int) bool {
	_ = "STUB: not implemented"
	return false
}

func (d *digitalPinConfig) SetDirectionInput() bool { _ = "STUB: not implemented"; return false }

func (d *digitalPinConfig) SetActiveLow() bool { _ = "STUB: not implemented"; return false }

func (d *digitalPinConfig) SetBias(bias int) bool { _ = "STUB: not implemented"; return false }

func (d *digitalPinConfig) SetDrive(drive int) bool { _ = "STUB: not implemented"; return false }

func (d *digitalPinConfig) SetDebounce(period time.Duration) bool {
	_ = "STUB: not implemented"
	return false
}

func (d *digitalPinConfig) SetEventHandlerForEdge(
	handler func(int, time.Duration, string, uint32, uint32),
	edge int,
) bool {
	_ = "STUB: not implemented"
	return false
}

//nolint:nonamedreturns // useful here
func (d *digitalPinConfig) SetPollForEdgeDetection(
	pollInterval time.Duration,
	pollQuitChan chan struct{},
) (changed bool) {
	_ = "STUB: not implemented"
	return false
}
