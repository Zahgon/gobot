//go:build example
// +build example

package main

import (
	"fmt"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/api"
)

func main() {
	gbot := gobot.NewManager()

	api.NewAPI(gbot).Start()

	gbot.AddCommand("echo", func(params map[string]interface{}) interface{} {
		return params["a"]
	})

	loopback := NewLoopbackAdaptor("/dev/null")
	ping := NewPingDriver(loopback, "1")

	work := func() {
		gobot.Every(5*time.Second, func() {
			fmt.Println(ping.Ping())
		})
	}
	r := gobot.NewRobot("TestBot",
		[]gobot.Connection{loopback},
		[]gobot.Device{ping},
		work,
	)

	r.AddCommand("hello", func(params map[string]interface{}) interface{} {
		return fmt.Sprintf("Hello, %v!", params["greeting"])
	})

	gbot.AddRobot(r)
	if err := gbot.Start(); err != nil {
		fmt.Println(err)
	}
}

var _ gobot.Adaptor = (*loopbackAdaptor)(nil)

type loopbackAdaptor struct {
	name string
	port string
}

func (t *loopbackAdaptor) Finalize() error  { _ = "STUB: not implemented"; return nil }
func (t *loopbackAdaptor) Connect() error   { _ = "STUB: not implemented"; return nil }
func (t *loopbackAdaptor) Name() string     { _ = "STUB: not implemented"; return "" }
func (t *loopbackAdaptor) SetName(n string) { _ = "STUB: not implemented"; return }
func (t *loopbackAdaptor) Port() string     { _ = "STUB: not implemented"; return "" }

func NewLoopbackAdaptor(port string) *loopbackAdaptor { _ = "STUB: not implemented"; return nil }

var _ gobot.Driver = (*pingDriver)(nil)

type pingDriver struct {
	gobot.Eventer
	gobot.Commander

	name       string
	pin        string
	connection gobot.Connection
}

func (t *pingDriver) Start() error     { _ = "STUB: not implemented"; return nil }
func (t *pingDriver) Halt() error      { _ = "STUB: not implemented"; return nil }
func (t *pingDriver) Name() string     { _ = "STUB: not implemented"; return "" }
func (t *pingDriver) SetName(n string) { _ = "STUB: not implemented"; return }
func (t *pingDriver) Pin() string      { _ = "STUB: not implemented"; return "" }
func (t *pingDriver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func NewPingDriver(adaptor *loopbackAdaptor, pin string) *pingDriver {
	_ = "STUB: not implemented"
	return nil
}

func (t *pingDriver) Ping() string { _ = "STUB: not implemented"; return "" }
