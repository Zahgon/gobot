package gobot

import (
	"io"
	"time"
)

type DigitalPinOptioner interface {
	SetLabel(label string) (changed bool)

	SetDirectionOutput(initialState int) (changed bool)

	SetDirectionInput() (changed bool)

	SetActiveLow() (changed bool)

	SetBias(bias int) (changed bool)

	SetDrive(drive int) (changed bool)

	SetDebounce(period time.Duration) (changed bool)

	SetEventHandlerForEdge(handler func(lineOffset int, timestamp time.Duration, detectedEdge string, seqno uint32,
		lseqno uint32), edge int) (changed bool)

	SetPollForEdgeDetection(pollInterval time.Duration, pollQuitChan chan struct{}) (changed bool)
}

type DigitalPinOptionApplier interface {
	ApplyOptions(options ...func(DigitalPinOptioner) bool) error
}

type DigitalPinner interface {
	Export() error

	Unexport() error

	Read() (int, error)

	Write(val int) error

	DigitalPinOptionApplier
}

type DigitalPinValuer interface {
	DirectionBehavior() string
}

type DigitalPinnerProvider interface {
	DigitalPin(id string) (DigitalPinner, error)
}

type PWMPinner interface {
	Export() error

	Unexport() error

	Enabled() (bool, error)

	SetEnabled(val bool) error

	Polarity() (bool, error)

	SetPolarity(normal bool) error

	Period() (uint32, error)

	SetPeriod(period uint32) error

	DutyCycle() (uint32, error)

	SetDutyCycle(dutyCyle uint32) error
}

type PWMPinnerProvider interface {
	PWMPin(id string) (PWMPinner, error)
}

type AnalogPinner interface {
	Read() (int, error)

	Write(val int) error
}

type I2cSystemDevicer interface {
	ReadByte(address int) (byte, error)

	ReadByteData(address int, reg uint8) (uint8, error)

	ReadWordData(address int, reg uint8) (uint16, error)

	ReadBlockData(address int, reg uint8, data []byte) error

	WriteByte(address int, val byte) error

	WriteByteData(address int, reg uint8, val uint8) error

	WriteBlockData(address int, reg uint8, data []byte) error

	WriteWordData(address int, reg uint8, val uint16) error

	WriteBytes(address int, data []byte) error

	Read(address int, b []byte) (int, error)

	Write(address int, b []byte) (n int, err error)

	Close() error
}

type SpiSystemDevicer interface {
	TxRx(tx []byte, rx []byte) error

	Close() error
}

//nolint:iface // ok for now
type OneWireSystemDevicer interface {
	ID() string

	ReadData(command string, data []byte) error

	WriteData(command string, data []byte) error

	ReadInteger(command string) (int, error)

	WriteInteger(command string, val int) error

	Close() error
}

type BusOperations interface {
	ReadByteData(reg uint8) (uint8, error)

	ReadBlockData(reg uint8, data []byte) error

	WriteByteData(reg uint8, val uint8) error

	WriteBlockData(reg uint8, data []byte) error

	WriteByte(val byte) error

	WriteBytes(data []byte) error
}

type I2cOperations interface {
	io.ReadWriteCloser
	BusOperations

	ReadByte() (byte, error)

	ReadWordData(reg uint8) (uint16, error)

	WriteWordData(reg uint8, val uint16) error
}

type SpiOperations interface {
	BusOperations

	ReadCommandData(command []byte, data []byte) error

	Close() error
}

//nolint:iface // ok for now
type OneWireOperations interface {
	ID() string

	ReadData(command string, data []byte) error

	WriteData(command string, data []byte) error

	ReadInteger(command string) (int, error)

	WriteInteger(command string, val int) error

	Close() error
}

type Adaptor interface {
	Name() string

	SetName(name string)

	Connect() error

	Finalize() error
}

type BLEConnector interface {
	Adaptor

	Reconnect() error
	Disconnect() error
	Address() string

	ReadCharacteristic(cUUID string) ([]byte, error)
	WriteCharacteristic(cUUID string, data []byte) error
	Subscribe(cUUID string, f func(data []byte)) error
	WithoutResponses(use bool)
}

type Porter interface {
	Port() string
}
