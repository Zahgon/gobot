//go:build example
// +build example

package main

import (
	"fmt"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/i2c"
	"gobot.io/x/gobot/v2/platforms/asus/tinkerboard"
)

func main() {
	a := tinkerboard.NewAdaptor()
	adxl := i2c.NewADXL345Driver(a)

	work := func() {
		gobot.Every(1000*time.Millisecond, func() {
			if x, y, z, err := adxl.XYZ(); err != nil {
				fmt.Println(err)
			} else {
				fmt.Printf("x: %.7f | y: %.7f | z: %.7f \n", x, y, z)
			}
		})
	}

	robot := gobot.NewRobot("mpBot",
		[]gobot.Connection{a},
		[]gobot.Device{adxl},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
