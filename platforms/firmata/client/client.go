package client

import (
	"errors"
	"io"
	"sync/atomic"
	"time"

	"gobot.io/x/gobot/v2"
)

const (
	Input  = 0x00
	Output = 0x01
	Analog = 0x02
	Pwm    = 0x03
	Servo  = 0x04
)

const (
	ProtocolVersion          byte = 0xF9
	SystemReset              byte = 0xFF
	DigitalMessage           byte = 0x90
	DigitalMessageRangeStart byte = 0x90
	DigitalMessageRangeEnd   byte = 0x9F
	AnalogMessage            byte = 0xE0
	AnalogMessageRangeStart  byte = 0xE0
	AnalogMessageRangeEnd    byte = 0xEF
	ReportAnalog             byte = 0xC0
	ReportDigital            byte = 0xD0
	PinMode                  byte = 0xF4
	StartSysex               byte = 0xF0
	EndSysex                 byte = 0xF7
	CapabilityQuery          byte = 0x6B
	CapabilityResponse       byte = 0x6C
	PinStateQuery            byte = 0x6D
	PinStateResponse         byte = 0x6E
	AnalogMappingQuery       byte = 0x69
	AnalogMappingResponse    byte = 0x6A
	StringData               byte = 0x71
	I2CRequest               byte = 0x76
	I2CReply                 byte = 0x77
	I2CConfig                byte = 0x78
	FirmwareQuery            byte = 0x79
	I2CModeWrite             byte = 0x00
	I2CModeRead              byte = 0x01
	I2CModeContinuousRead    byte = 0x02
	I2CModeStopReading       byte = 0x03
	ServoConfig              byte = 0x70
)

var (
	ErrConnected = errors.New("client is already connected")
)

type Client struct {
	gobot.Eventer

	pins            []Pin
	FirmwareName    string
	ProtocolVersion string
	connecting      atomic.Value
	connected       atomic.Value
	connection      io.ReadWriteCloser
	analogPins      []int
	ConnectTimeout  time.Duration
}

type Pin struct {
	SupportedModes []int
	Mode           int
	Value          int
	State          int
	AnalogChannel  int
}

type I2cReply struct {
	Address  int
	Register int
	Data     []byte
}

func New() *Client { _ = "STUB: not implemented"; return nil }

func (b *Client) setConnecting(c bool) { _ = "STUB: not implemented"; return }

func (b *Client) setConnected(c bool) { _ = "STUB: not implemented"; return }

func (b *Client) Disconnect() error { _ = "STUB: not implemented"; return nil }

func (b *Client) Connecting() bool {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // ok here
	return false
}

func (b *Client) Connected() bool {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // ok here
	return false
}

func (b *Client) Pins() []Pin { _ = "STUB: not implemented"; return nil }

func (b *Client) Connect(conn io.ReadWriteCloser) error { _ = "STUB: not implemented"; return nil }

func (b *Client) Reset() error { _ = "STUB: not implemented"; return nil }

func (b *Client) SetPinMode(pin int, mode int) error { _ = "STUB: not implemented"; return nil }

func (b *Client) DigitalWrite(pin int, value int) error { _ = "STUB: not implemented"; return nil }

func (b *Client) ServoConfig(pin int, maximum int, minimum int) error {
	_ = "STUB: not implemented"
	return nil
}

func (b *Client) AnalogWrite(pin int, value int) error { _ = "STUB: not implemented"; return nil }

func (b *Client) FirmwareQuery() error { _ = "STUB: not implemented"; return nil }

func (b *Client) PinStateQuery(pin int) error { _ = "STUB: not implemented"; return nil }

func (b *Client) ProtocolVersionQuery() error { _ = "STUB: not implemented"; return nil }

func (b *Client) CapabilitiesQuery() error { _ = "STUB: not implemented"; return nil }

func (b *Client) AnalogMappingQuery() error { _ = "STUB: not implemented"; return nil }

func (b *Client) ReportDigital(pin int, state int) error { _ = "STUB: not implemented"; return nil }

func (b *Client) ReportAnalog(pin int, state int) error { _ = "STUB: not implemented"; return nil }

func (b *Client) I2cRead(address int, numBytes int) error { _ = "STUB: not implemented"; return nil }

func (b *Client) I2cWrite(address int, data []byte) error { _ = "STUB: not implemented"; return nil }

func (b *Client) I2cConfig(delay int) error { _ = "STUB: not implemented"; return nil }

func (b *Client) togglePinReporting(pin int, state int, mode byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (b *Client) WriteSysex(data []byte) error { _ = "STUB: not implemented"; return nil }

func (b *Client) write(data []byte) error { _ = "STUB: not implemented"; return nil }

func (b *Client) read(n int) ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (b *Client) process() error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later
