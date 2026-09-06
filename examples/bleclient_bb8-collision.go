//go:build example
// +build example

package main

import (
	"fmt"
	"os"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/ble/sphero"
	"gobot.io/x/gobot/v2/platforms/bleclient"
)

func main() {
	bleAdaptor := bleclient.NewAdaptor(os.Args[1])
	bb := sphero.NewBB8Driver(bleAdaptor)

	work := func() {
		_ = bb.On("collision", func(data interface{}) {
			fmt.Printf("collision detected = %+v \n", data)
			bb.SetRGB(255, 0, 0)
		})

		bb.SetRGB(0, 255, 0)
		bb.Roll(80, 0)
	}

	robot := gobot.NewRobot("bb8",
		[]gobot.Connection{bleAdaptor},
		[]gobot.Device{bb},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
