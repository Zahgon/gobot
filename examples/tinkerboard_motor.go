//go:build example
// +build example

package main

import (
	"fmt"
	"log"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/gpio"
	"gobot.io/x/gobot/v2/platforms/asus/tinkerboard"
)

func main() {
	adaptor := tinkerboard.NewAdaptor()
	motor := gpio.NewMotorDriver(adaptor, "32", gpio.WithMotorAnalog())

	work := func() {
		fmt.Println("first try full speed for 5 seconds...")
		if err := motor.On(); err != nil {
			log.Println(err)
		}

		time.Sleep(5 * time.Second)

		fmt.Println("second switch off for 5 seconds...")
		if err := motor.Off(); err != nil {
			log.Println(err)
		}

		time.Sleep(5 * time.Second)

		fmt.Println("finally fade in and out forever...")
		speed := byte(0)
		fadeAmount := byte(15)

		gobot.Every(100*time.Millisecond, func() {
			if err := motor.SetSpeed(speed); err != nil {
				log.Println(err)
			}
			speed = speed + fadeAmount
			if speed == 0 || speed == 255 {
				fadeAmount = -fadeAmount
			}
		})
	}

	robot := gobot.NewRobot("motorBot",
		[]gobot.Connection{adaptor},
		[]gobot.Device{motor},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
