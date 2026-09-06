package tello

import (
	"bytes"
	"io"
	"net"
	"sync"

	"gobot.io/x/gobot/v2"
)

const (
	BounceEvent = "bounce"

	ConnectedEvent = "connected"

	FlightDataEvent = "flightdata"

	TakeoffEvent = "takeoff"

	LandingEvent = "landing"

	PalmLandingEvent = "palm-landing"

	FlipEvent = "flip"

	TimeEvent = "time"

	LogEvent = "log"

	WifiDataEvent = "wifidata"

	LightStrengthEvent = "lightstrength"

	SetExposureEvent = "setexposure"

	VideoFrameEvent = "videoframe"

	SetVideoEncoderRateEvent = "setvideoencoder"
)

const (
	messageStart   = 0x00cc
	wifiMessage    = 0x001a
	videoRateQuery = 0x0028
	lightMessage   = 0x0035
	flightMessage  = 0x0056
	logMessage     = 0x1050

	videoEncoderRateCommand = 0x0020
	videoStartCommand       = 0x0025
	exposureCommand         = 0x0034
	timeCommand             = 0x0046
	stickCommand            = 0x0050
	takeoffCommand          = 0x0054
	landCommand             = 0x0055
	flipCommand             = 0x005c
	throwtakeoffCommand     = 0x005d
	palmLandCommand         = 0x005e
	bounceCommand           = 0x1053
)

type FlipType int

const (
	FlipFront FlipType = 0

	FlipLeft FlipType = 1

	FlipBack FlipType = 2

	FlipRight FlipType = 3

	FlipForwardLeft FlipType = 4

	FlipBackLeft FlipType = 5

	FlipBackRight FlipType = 6

	FlipForwardRight FlipType = 7
)

type VideoBitRate int

const (
	VideoBitRateAuto VideoBitRate = 0

	VideoBitRate1M VideoBitRate = 1

	VideoBitRate15M VideoBitRate = 2

	VideoBitRate2M VideoBitRate = 3

	VideoBitRate3M VideoBitRate = 4

	VideoBitRate4M VideoBitRate = 5
)

type FlightData struct {
	BatteryLow               bool
	BatteryLower             bool
	BatteryPercentage        int8
	CameraState              int8
	DroneBatteryLeft         int16
	DroneFlyTimeLeft         int16
	DroneHover               bool
	EmOpen                   bool
	Flying                   bool
	OnGround                 bool
	EastSpeed                int16
	ElectricalMachineryState int16
	FactoryMode              bool
	FlyMode                  int8
	FlyTime                  int16
	FrontIn                  bool
	FrontLSC                 bool
	FrontOut                 bool
	GravityState             bool
	VerticalSpeed            int16
	Height                   int16
	ImuCalibrationState      int8
	NorthSpeed               int16
	ThrowFlyTimer            int8

	DownVisualState bool
	BatteryState    bool
	ImuState        bool
	OutageRecording bool
	PowerState      bool
	PressureState   bool
	TemperatureHigh bool
	WindState       bool
}

type WifiData struct {
	Disturb  int8
	Strength int8
}

type Driver struct {
	gobot.Eventer

	name              string
	reqAddr           string
	cmdConn           io.WriteCloser
	videoConn         *net.UDPConn
	respPort          string
	videoPort         string
	cmdMutex          sync.Mutex
	seq               int16
	rx, ry, lx, ly    float32
	throttle          int
	bouncing          bool
	doneCh            chan struct{}
	doneChReaderCount int32
}

func NewDriver(port string) *Driver { _ = "STUB: not implemented"; return nil }

func NewDriverWithIP(ip string, port string) *Driver { _ = "STUB: not implemented"; return nil }

func (d *Driver) Name() string { _ = "STUB: not implemented"; return "" }

func (d *Driver) SetName(n string) { _ = "STUB: not implemented"; return }

func (d *Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (d *Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) TakeOff() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) ThrowTakeOff() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Land() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) StopLanding() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) PalmLand() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) StartVideo() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) SetExposure(level int) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) SetVideoEncoderRate(rate VideoBitRate) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) SetFastMode() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) SetSlowMode() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Rate() error { _ = "STUB: not implemented"; return nil }

func bound(x, y float32) float32 {
	_ = "STUB: not implemented" //nolint:unparam // keep y as parameter
	return 0
}

//nolint:nonamedreturns // sufficient here
func (d *Driver) Vector() (x, y, z, psi float32) { _ = "STUB: not implemented"; return 0, 0, 0, 0 }

func (d *Driver) AddVector(x, y, z, psi float32) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) SetVector(x, y, z, psi float32) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) SetX(x float32) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) SetY(y float32) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) SetZ(z float32) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) SetPsi(psi float32) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Up(val int) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Down(val int) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Forward(val int) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Backward(val int) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Right(val int) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Left(val int) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Clockwise(val int) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) CounterClockwise(val int) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Hover() { _ = "STUB: not implemented"; return }

func (d *Driver) CeaseRotation() { _ = "STUB: not implemented"; return }

func (d *Driver) Bounce() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Flip(direction FlipType) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) FrontFlip() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) BackFlip() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) RightFlip() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) LeftFlip() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) ParseFlightData(b []byte) (*FlightData, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *Driver) SendStickCommand() error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

func (d *Driver) SendDateTime() error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

func (d *Driver) SendCommand(cmd string) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) handleResponse(r io.Reader) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) processVideo() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) createPacket(cmd int16, pktType byte, pktLen int16) (*bytes.Buffer, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *Driver) connectionString() string { _ = "STUB: not implemented"; return "" }

//nolint:gosec // TODO: fix later

func (d *Driver) addDoneChReaderCount(delta int32) { _ = "STUB: not implemented"; return }

func (f *FlightData) AirSpeed() float64 { _ = "STUB: not implemented"; return 0 }

func (f *FlightData) GroundSpeed() float64 { _ = "STUB: not implemented"; return 0 }
