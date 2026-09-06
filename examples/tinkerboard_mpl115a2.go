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
	board := tinkerboard.NewAdaptor()
	mpl115a2 := i2c.NewMPL115A2Driver(board)

	work := func() {
		gobot.Every(2*time.Second, func() {
			if press, err := mpl115a2.Pressure(); err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Pressure [kPa]", press)
			}

			if temp, err := mpl115a2.Temperature(); err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Temperature [°C]", temp)
			}

			fmt.Println("-------------")
		})
	}

	robot := gobot.NewRobot("mpl115Bot",
		[]gobot.Connection{board},
		[]gobot.Device{mpl115a2},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
