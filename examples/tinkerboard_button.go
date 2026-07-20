//go:build example
// +build example

package main

import (
	"fmt"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/gpio"
	"gobot.io/x/gobot/v2/platforms/asus/tinkerboard"
)

func main() {
	const (
		buttonPin = "22"
		ledPin    = "7"
	)

	a := tinkerboard.NewAdaptor()
	button := gpio.NewButtonDriver(a, buttonPin, gpio.WithButtonPollInterval(100*time.Millisecond))
	led := gpio.NewLedDriver(a, ledPin)
	if err := led.On(); err != nil {
		fmt.Println(err)
	}

	work := func() {
		if err := button.On(gpio.Error, func(err interface{}) {
			fmt.Println("an error occurred:", err)
		}); err != nil {
			panic(err)
		}

		if err := button.On(gpio.ButtonPush, func(interface{}) {
			fmt.Println("button pressed")
			if err := led.On(); err != nil {
				fmt.Println(err)
			}
		}); err != nil {
			panic(err)
		}

		if err := button.On(gpio.ButtonRelease, func(interface{}) {
			fmt.Println("button released")
			if err := led.Off(); err != nil {
				fmt.Println(err)
			}
		}); err != nil {
			panic(err)
		}
	}

	robot := gobot.NewRobot("buttonBot",
		[]gobot.Connection{a},
		[]gobot.Device{button, led},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
