package bebop

type drone interface {
	TakeOff() error
	Land() error
	Up(n int) error
	Down(n int) error
	Left(n int) error
	Right(n int) error
	Forward(n int) error
	Backward(n int) error
	Clockwise(n int) error
	CounterClockwise(n int) error
	Stop() error
	Connect() error
	Video() chan []byte
	StartRecording() error
	StopRecording() error
	HullProtection(protect bool) error
	Outdoor(outdoor bool) error
	VideoEnable(enable bool) error
	VideoStreamMode(mode int8) error
}

type Adaptor struct {
	name    string
	drone   drone
	connect func(*Adaptor) error
}

func NewAdaptor() *Adaptor { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Name() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }

func (a *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }
