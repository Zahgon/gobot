//go:build !windows
// +build !windows

package firmata

const (
	ReceiveID = "6e400003b5a3f393e0a9e50e24dcca9e"

	TransmitID = "6e400002b5a3f393e0a9e50e24dcca9e"
)

type BLEAdaptor struct {
	*Adaptor
}

func NewBLEAdaptor(args ...interface{}) *BLEAdaptor { _ = "STUB: not implemented"; return nil }

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here
