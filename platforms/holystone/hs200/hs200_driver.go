package hs200

import (
	"net"
	"sync"

	"gobot.io/x/gobot/v2"
)

type Driver struct {
	name       string
	mutex      *sync.RWMutex
	stopc      chan struct{}
	cmd        []byte
	enabled    bool
	tcpaddress string
	udpaddress string
	udpconn    net.Conn
	tcpconn    net.Conn
}

func NewDriver(tcpaddress string, udpaddress string) *Driver { _ = "STUB: not implemented"; return nil }

func (d *Driver) Name() string { _ = "STUB: not implemented"; return "" }

func (d *Driver) SetName(n string) { _ = "STUB: not implemented"; return }

func (d *Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (d *Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) stop() { _ = "STUB: not implemented"; return }

func (d *Driver) flightLoop(stopc chan struct{}) { _ = "STUB: not implemented"; return }

func checksum(c []byte) byte { _ = "STUB: not implemented"; return 0 }

func (d *Driver) sendUDP() { _ = "STUB: not implemented"; return }

func (d *Driver) Enable() { _ = "STUB: not implemented"; return }

func (d *Driver) Disable() { _ = "STUB: not implemented"; return }

func (d *Driver) TakeOff() { _ = "STUB: not implemented"; return }

func (d *Driver) Land() { _ = "STUB: not implemented"; return }

func floatToCmdByte(cmd float32, mid byte, maxv byte) byte { _ = "STUB: not implemented"; return 0 }

func (d *Driver) Throttle(speed float32) { _ = "STUB: not implemented"; return }

func (d *Driver) Rotate(speed float32) { _ = "STUB: not implemented"; return }

func (d *Driver) Forward(speed float32) { _ = "STUB: not implemented"; return }

func (d *Driver) Right(speed float32) { _ = "STUB: not implemented"; return }
