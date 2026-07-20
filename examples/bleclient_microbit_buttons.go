//go:build example
// +build example

package main

import (
	"fmt"
	"os"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/ble/microbit"
	"gobot.io/x/gobot/v2/platforms/bleclient"
)

func main() {
	bleAdaptor := bleclient.NewAdaptor(os.Args[1])
	ubit := microbit.NewButtonDriver(bleAdaptor)

	work := func() {
		_ = ubit.On(microbit.ButtonAEvent, func(data interface{}) {
			fmt.Println("button A", data)
		})

		_ = ubit.On(microbit.ButtonBEvent, func(data interface{}) {
			fmt.Println("button B", data)
		})
	}

	robot := gobot.NewRobot("buttonBot",
		[]gobot.Connection{bleAdaptor},
		[]gobot.Device{ubit},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
