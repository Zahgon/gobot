//go:build example
// +build example

package main

import (
	"fmt"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/platforms/dji/tello"
)

func main() {
	drone := tello.NewDriver("8888")

	work := func() {
		if err := drone.TakeOff(); err != nil {
			fmt.Println(err)
		}

		gobot.After(5*time.Second, func() {
			if err := drone.Land(); err != nil {
				fmt.Println(err)
			}
		})
	}

	robot := gobot.NewRobot("tello",
		[]gobot.Connection{},
		[]gobot.Device{drone},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
