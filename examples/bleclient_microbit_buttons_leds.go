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
	buttons := microbit.NewButtonDriver(bleAdaptor)
	leds := microbit.NewLEDDriver(bleAdaptor)

	work := func() {
		_ = buttons.On(microbit.ButtonAEvent, func(data interface{}) {
			if data.([]byte)[0] == 1 {
				if err := leds.UpLeftArrow(); err != nil {
					fmt.Println(err)
				}
				return
			}

			if err := leds.Blank(); err != nil {
				fmt.Println(err)
			}
		})

		_ = buttons.On(microbit.ButtonBEvent, func(data interface{}) {
			if data.([]byte)[0] == 1 {
				if err := leds.UpRightArrow(); err != nil {
					fmt.Println(err)
				}
				return
			}

			if err := leds.Blank(); err != nil {
				fmt.Println(err)
			}
		})
	}

	robot := gobot.NewRobot("buttonBot",
		[]gobot.Connection{bleAdaptor},
		[]gobot.Device{buttons, leds},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
