//go:build !windows
// +build !windows

package firmata

import (
	"io"
)

type TCPAdaptor struct {
	*Adaptor
}

func NewTCPAdaptor(args ...interface{}) *TCPAdaptor { _ = "STUB: not implemented"; return nil }

//nolint:forcetypeassert // ok here

func connect(address string) (io.ReadWriteCloser, error) {
	_ = "STUB: not implemented"
	return *new(io.ReadWriteCloser), nil
}
