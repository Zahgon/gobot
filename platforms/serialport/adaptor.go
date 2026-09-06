package serialport

import (
	"io"
)

type configuration struct {
	name     string
	baudRate int
}

type Adaptor struct {
	port string
	cfg  *configuration

	sp          io.ReadWriteCloser
	connectFunc func(string, int) (io.ReadWriteCloser, error)
}

func NewAdaptor(port string, opts ...optionApplier) *Adaptor { _ = "STUB: not implemented"; return nil }

func WithName(name string) optionApplier { _ = "STUB: not implemented"; return *new(optionApplier) }

func WithBaudRate(baudRate int) optionApplier {
	_ = "STUB: not implemented"
	return *new(optionApplier)
}

func (a *Adaptor) Name() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }

func (a *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Disconnect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Reconnect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Port() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) IsConnected() bool { _ = "STUB: not implemented"; return false }

func (a *Adaptor) SerialRead(pData []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (a *Adaptor) SerialWrite(data []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }
