package parrot

import (
	"bytes"
	"sync"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/ble"
)

const (
	pcmdChara     = "9a66fa0a0800919111e4012d1540cb8e"
	commandChara  = "9a66fa0b0800919111e4012d1540cb8e"
	priorityChara = "9a66fa0c0800919111e4012d1540cb8e"

	flightStatusChara = "9a66fb0e0800919111e4012d1540cb8e"
	batteryChara      = "9a66fb0f0800919111e4012d1540cb8e"

	flatTrimChanged    = 0
	flyingStateChanged = 1

	flyingStateLanded    = 0
	flyingStateTakeoff   = 1
	flyingStateHovering  = 2
	flyingStateFlying    = 3
	flyingStateLanding   = 4
	flyingStateEmergency = 5
	flyingStateRolling   = 6

	BatteryEvent        = "battery"
	FlightStatusEvent   = "flightstatus"
	TakeoffEvent        = "takeoff"
	HoveringEvent       = "hovering"
	FlyingEvent         = "flying"
	LandingEvent        = "landing"
	LandedEvent         = "landed"
	EmergencyEvent      = "emergency"
	RollingEvent        = "rolling"
	FlatTrimChangeEvent = "flattrimchange"

	LightFixed      = 0
	LightBlinked    = 1
	LightOscillated = 3

	ClawOpen   = 0
	ClawClosed = 1
)

type MinidroneDriver struct {
	*ble.Driver
	gobot.Eventer

	stepsfa0a uint16
	stepsfa0b uint16
	pcmdMutex sync.Mutex
	flying    bool
	Pcmd      Pcmd
}

type Pcmd struct {
	Flag  int
	Roll  int
	Pitch int
	Yaw   int
	Gaz   int
	Psi   float32
}

func NewMinidroneDriver(a gobot.BLEConnector, opts ...ble.OptionApplier) *MinidroneDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MinidroneDriver) GenerateAllStates() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) TakeOff() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) Land() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) FlatTrim() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) Emergency() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) TakePicture() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) StartPcmd() { _ = "STUB: not implemented"; return }

func (d *MinidroneDriver) Up(val int) error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) Down(val int) error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) Forward(val int) error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) Backward(val int) error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) Right(val int) error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) Left(val int) error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) Clockwise(val int) error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) CounterClockwise(val int) error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) Stop() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) StartRecording() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) StopRecording() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) HullProtection(protect bool) error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) Outdoor(outdoor bool) error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) FrontFlip() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) BackFlip() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) RightFlip() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) LeftFlip() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) LightControl(id uint8, mode uint8, intensity uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *MinidroneDriver) ClawControl(id uint8, mode uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *MinidroneDriver) GunControl(id uint8) error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) shutdown() error { _ = "STUB: not implemented"; return nil }

func (d *MinidroneDriver) generateAnimation(direction int8) *bytes.Buffer {
	_ = "STUB: not implemented"
	return nil
}

func (d *MinidroneDriver) generatePcmd() *bytes.Buffer { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

func (d *MinidroneDriver) processFlightStatus(data []byte) { _ = "STUB: not implemented"; return }

func ValidatePitch(data float64, offset float64) int { _ = "STUB: not implemented"; return 0 }

func validatePitch(val int) int { _ = "STUB: not implemented"; return 0 }
