package joystick

import (
	"time"

	js "github.com/0xcafed00d/joystick"

	"gobot.io/x/gobot/v2"
)

const (
	Dualshock3 = "dualshock3"

	Dualshock4 = "dualshock4"

	Dualsense = "dualsense"

	TFlightHotasX = "tflightHotasX"

	Xbox360 = "xbox360"

	Xbox360RockBandDrums = "xbox360RockBandDrums"

	XboxOne = "xboxOne"

	Shield = "shield"

	NintendoSwitchPair = "joyconPair"
)

type Driver struct {
	gobot.Eventer

	name        string
	interval    time.Duration
	connection  gobot.Connection
	configPath  string
	config      joystickConfig
	buttonState map[int]bool
	axisState   map[int]int

	halt chan bool
}

type pair struct {
	Name string `json:"name"`
	ID   int    `json:"id"`
}

type joystickConfig struct {
	Name    string `json:"name"`
	GUID    string `json:"guid"`
	Axis    []pair `json:"axis"`
	Buttons []pair `json:"buttons"`
}

func NewDriver(a *Adaptor, config string, v ...time.Duration) *Driver {
	_ = "STUB: not implemented"
	return nil
}

func (j *Driver) Name() string { _ = "STUB: not implemented"; return "" }

func (j *Driver) SetName(n string) { _ = "STUB: not implemented"; return }

func (j *Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (j *Driver) adaptor() *Adaptor {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // ok here
	return nil
}

func (j *Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (j *Driver) initConfig() error { _ = "STUB: not implemented"; return nil }

func (j *Driver) initEvents() { _ = "STUB: not implemented"; return }

//nolint:perfsprint // ok here
//nolint:perfsprint // ok here

func (j *Driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (j *Driver) handleButtons(state js.State) error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:perfsprint // ok here

//nolint:perfsprint // ok here

func (j *Driver) handleAxes(state js.State) error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

func (j *Driver) findName(id uint8, list []pair) string { _ = "STUB: not implemented"; return "" }

func (j *Driver) findID(name string, list []pair) int { _ = "STUB: not implemented"; return 0 }

func (j *Driver) loadFile() error { _ = "STUB: not implemented"; return nil }
