package ble

import (
	"sync"

	"gobot.io/x/gobot/v2"
)

type SerialPortDriver struct {
	*Driver

	rid string
	tid string

	responseData  []byte
	responseMutex sync.Mutex
}

func NewSerialPortDriver(a gobot.BLEConnector, rid string, tid string, opts ...OptionApplier) *SerialPortDriver {
	_ = "STUB: not implemented"
	return nil
}

func (p *SerialPortDriver) Open() error { _ = "STUB: not implemented"; return nil }

func (p *SerialPortDriver) Read(b []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (p *SerialPortDriver) Write(b []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (p *SerialPortDriver) Close() error { _ = "STUB: not implemented"; return nil }

func (p *SerialPortDriver) Address() string { _ = "STUB: not implemented"; return "" }
