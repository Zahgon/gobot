package system

import (
	"time"

	gpiocdev "github.com/warthog618/go-gpiocdev"

	"gobot.io/x/gobot/v2"
)

const systemCdevDebug = false

type cdevLine interface {
	SetValue(value int) error
	Value() (int, error)
	Close() error
}

type digitalPinCdev struct {
	*digitalPinConfig

	chipName string
	pin      int
	line     cdevLine
}

var digitalPinCdevReconfigure = digitalPinCdevReconfigureLine

var (
	digitalPinCdevUsed      = map[bool]string{true: "used", false: "unused"}
	digitalPinCdevActiveLow = map[bool]string{true: "low", false: "high"}
	digitalPinCdevDebounced = map[bool]string{true: "debounced", false: "not debounced"}
)

var digitalPinCdevDirection = map[gpiocdev.LineDirection]string{
	gpiocdev.LineDirectionUnknown: "unknown direction",
	gpiocdev.LineDirectionInput:   "input", gpiocdev.LineDirectionOutput: "output",
}

var digitalPinCdevDrive = map[gpiocdev.LineDrive]string{
	gpiocdev.LineDrivePushPull: "push-pull", gpiocdev.LineDriveOpenDrain: "open-drain",
	gpiocdev.LineDriveOpenSource: "open-source",
}

var digitalPinCdevBias = map[gpiocdev.LineBias]string{
	gpiocdev.LineBiasUnknown: "unknown", gpiocdev.LineBiasDisabled: "disabled",
	gpiocdev.LineBiasPullUp: "pull-up", gpiocdev.LineBiasPullDown: "pull-down",
}

var digitalPinCdevEdgeDetect = map[gpiocdev.LineEdge]string{
	gpiocdev.LineEdgeNone: "no", gpiocdev.LineEdgeRising: "rising",
	gpiocdev.LineEdgeFalling: "falling", gpiocdev.LineEdgeBoth: "both",
}

var digitalPinCdevEventClock = map[gpiocdev.LineEventClock]string{
	gpiocdev.LineEventClockMonotonic: "monotonic",
	gpiocdev.LineEventClockRealtime:  "realtime",
}

func newDigitalPinCdev(chipName string, pin int, options ...func(gobot.DigitalPinOptioner) bool) *digitalPinCdev {
	_ = "STUB: not implemented"
	return nil
}

func (d *digitalPinCdev) ApplyOptions(options ...func(gobot.DigitalPinOptioner) bool) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *digitalPinCdev) DirectionBehavior() string { _ = "STUB: not implemented"; return "" }

func (d *digitalPinCdev) Export() error { _ = "STUB: not implemented"; return nil }

func (d *digitalPinCdev) Unexport() error { _ = "STUB: not implemented"; return nil }

func (d *digitalPinCdev) Write(val int) error { _ = "STUB: not implemented"; return nil }

func (d *digitalPinCdev) Read() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *digitalPinCdev) ListLines() error { _ = "STUB: not implemented"; return nil }

func (d *digitalPinCdev) List() error { _ = "STUB: not implemented"; return nil }

func digitalPinCdevReconfigureLine(d *digitalPinCdev, forceInput bool) error {
	_ = "STUB: not implemented"
	return nil
}

func digitalPinCdevGetWrappedEventHandler(
	handler func(int, time.Duration, string, uint32, uint32),
) func(gpiocdev.LineEvent) {
	_ = "STUB: not implemented"
	return nil
}

func digitalPinCdevFmtLine(li gpiocdev.LineInfo) string { _ = "STUB: not implemented"; return "" }

func digitalPinCdevFmtLineConfig(cfg gpiocdev.LineConfig) string {
	_ = "STUB: not implemented"
	return ""
}
