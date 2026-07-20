//go:build example
// +build example

//nolint:gosec // ok here
package main

import (
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/common/spherocommon"
	"gobot.io/x/gobot/v2/drivers/serial"
	"gobot.io/x/gobot/v2/drivers/serial/sphero"
	"gobot.io/x/gobot/v2/platforms/serialport"
)

type conway struct {
	alive    bool
	age      int
	contacts int
	cell     *sphero.SpheroDriver
}

func main() {
	manager := gobot.NewManager()

	spheros := []string{
		"/dev/rfcomm0",
		"/dev/rfcomm1",
		"/dev/rfcomm2",
	}

	for _, port := range spheros {
		spheroAdaptor := serialport.NewAdaptor(port)

		cell := sphero.NewSpheroDriver(spheroAdaptor, serial.WithName("Sphero"+port))

		work := func() {
			conway := new(conway)
			conway.cell = cell

			conway.birth()

			_ = cell.On(spherocommon.CollisionEvent, func(data interface{}) {
				conway.contact()
			})

			gobot.Every(3*time.Second, func() {
				if conway.alive {
					conway.movement()
				}
			})

			gobot.Every(10*time.Second, func() {
				if conway.alive {
					conway.birthday()
				}
			})
		}

		robot := gobot.NewRobot("conway",
			[]gobot.Connection{spheroAdaptor},
			[]gobot.Device{cell},
			work,
		)

		manager.AddRobot(robot)
	}

	if err := manager.Start(); err != nil {
		panic(err)
	}
}

func (c *conway) resetContacts() { _ = "STUB: not implemented"; return }

func (c *conway) contact() { _ = "STUB: not implemented"; return }

func (c *conway) rebirth() { _ = "STUB: not implemented"; return }

func (c *conway) birth() { _ = "STUB: not implemented"; return }

func (c *conway) life() { _ = "STUB: not implemented"; return }

func (c *conway) death() { _ = "STUB: not implemented"; return }

func (c *conway) enoughContacts() bool { _ = "STUB: not implemented"; return false }

func (c *conway) birthday() { _ = "STUB: not implemented"; return }

func (c *conway) movement() { _ = "STUB: not implemented"; return }
