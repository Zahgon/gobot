package gobot

import (
	"os"
	"sync"
	"sync/atomic"
)

type JSONRobot struct {
	Name        string            `json:"name"`
	Commands    []string          `json:"commands"`
	Connections []*JSONConnection `json:"connections"`
	Devices     []*JSONDevice     `json:"devices"`
}

func NewJSONRobot(robot *Robot) *JSONRobot { _ = "STUB: not implemented"; return nil }

type Robot struct {
	Commander
	Eventer

	Name               string
	Work               func()
	connections        *Connections
	devices            *Devices
	trap               func(chan os.Signal)
	AutoRun            bool
	running            atomic.Value
	done               chan bool
	workRegistry       *RobotWorkRegistry
	WorkEveryWaitGroup *sync.WaitGroup
	WorkAfterWaitGroup *sync.WaitGroup
}

type Robots []*Robot

func (r *Robots) Len() int { _ = "STUB: not implemented"; return 0 }

func (r *Robots) Start(args ...interface{}) error { _ = "STUB: not implemented"; return nil }

func (r *Robots) Stop() error { _ = "STUB: not implemented"; return nil }

func (r *Robots) Each(f func(*Robot)) { _ = "STUB: not implemented"; return }

func NewRobot(v ...interface{}) *Robot { _ = "STUB: not implemented"; return nil }

func (r *Robot) Start(args ...interface{}) error { _ = "STUB: not implemented"; return nil }

func (r *Robot) Stop() error { _ = "STUB: not implemented"; return nil }

func (r *Robot) Running() bool { _ = "STUB: not implemented"; return false }

//nolint:forcetypeassert // no error return value, so there is no better way

func (r *Robot) Devices() *Devices { _ = "STUB: not implemented"; return nil }

func (r *Robot) AddDevice(d Device) Device { _ = "STUB: not implemented"; return *new(Device) }

func (r *Robot) Device(name string) Device { _ = "STUB: not implemented"; return *new(Device) }

func (r *Robot) Connections() *Connections { _ = "STUB: not implemented"; return nil }

func (r *Robot) AddConnection(c Connection) Connection {
	_ = "STUB: not implemented"
	return *new(Connection)
}

func (r *Robot) Connection(name string) Connection {
	_ = "STUB: not implemented"
	return *new(Connection)
}
