package client

import (
	"bytes"
	"net"
)

func validatePitch(val int) int { _ = "STUB: not implemented"; return 0 }

type tmpFrame struct {
	arstreamACK   ARStreamACK
	fragments     map[int][]byte
	frame         []byte
	waitForIframe bool
	frameFlags    int
}

type ARStreamACK struct {
	FrameNumber    int
	HighPacketsAck uint64
	LowPacketsAck  uint64
}

type ARStreamFrame struct {
	FrameNumber       int
	FrameFlags        int
	FragmentNumber    int
	FragmentsPerFrame int
	Frame             []byte
}

func NewARStreamFrame(buf []byte) ARStreamFrame {
	_ = "STUB: not implemented"
	return *new(ARStreamFrame)
}

type NetworkFrame struct {
	Type int
	Seq  int
	Id   int
	Size int
	Data []byte
}

func NewNetworkFrame(buf []byte) NetworkFrame { _ = "STUB: not implemented"; return *new(NetworkFrame) }

type Pcmd struct {
	Flag  int
	Roll  int
	Pitch int
	Yaw   int
	Gaz   int
	Psi   float32
}

type Bebop struct {
	IP               string
	NavData          map[string]string
	Pcmd             Pcmd
	tmpFrame         tmpFrame
	C2dPort          int
	D2cPort          int
	RTPStreamPort    int
	RTPControlPort   int
	DiscoveryPort    int
	c2dClient        *net.UDPConn
	d2cClient        *net.UDPConn
	discoveryClient  *net.TCPConn
	nwFrameGenerator *nwFrameGenerator
	video            chan []byte
	writeChan        chan []byte
}

func New() *Bebop { _ = "STUB: not implemented"; return nil }

func (b *Bebop) write(buf []byte) error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) Discover() error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) Connect() error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) FlatTrim() error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) GenerateAllStates() error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) TakeOff() error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) Land() error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) Up(val int) error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) Down(val int) error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) Forward(val int) error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) Backward(val int) error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) Right(val int) error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) Left(val int) error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) Clockwise(val int) error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) CounterClockwise(val int) error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) Stop() error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) generatePcmd() *bytes.Buffer { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

func (b *Bebop) createAck(frame NetworkFrame) *bytes.Buffer { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

func (b *Bebop) createPong(frame NetworkFrame) *bytes.Buffer { _ = "STUB: not implemented"; return nil }

func (b *Bebop) packetReceiver(buf []byte) { _ = "STUB: not implemented"; return }

func (b *Bebop) StartRecording() error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) StopRecording() error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) videoRecord(state byte) *bytes.Buffer { _ = "STUB: not implemented"; return nil }

func (b *Bebop) Video() chan []byte { _ = "STUB: not implemented"; return nil }

func (b *Bebop) HullProtection(protect bool) error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) Outdoor(outdoor bool) error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) VideoEnable(enable bool) error { _ = "STUB: not implemented"; return nil }

func (b *Bebop) VideoStreamMode(mode int8) error { _ = "STUB: not implemented"; return nil }

func bool2int8(b bool) int8 { _ = "STUB: not implemented"; return 0 }

func (b *Bebop) createARStreamACK(frame ARStreamFrame) *bytes.Buffer {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later
