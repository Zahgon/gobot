package leap

import (
	"io"
)

type Adaptor struct {
	name    string
	port    string
	ws      io.ReadWriteCloser
	connect func(string) (io.ReadWriteCloser, error)
}

func NewAdaptor(port string) *Adaptor { _ = "STUB: not implemented"; return nil }

func (l *Adaptor) Name() string { _ = "STUB: not implemented"; return "" }

func (l *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }

func (l *Adaptor) Port() string { _ = "STUB: not implemented"; return "" }

func (l *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (l *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }
