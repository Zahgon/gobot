//go:build example
// +build example

package main

import (
	"fmt"

	"gobot.io/x/gobot/v2/drivers/gpio"
	"gobot.io/x/gobot/v2/platforms/beagleboard/beaglebone"
)

func main() {

	beagleboneAdaptor := beaglebone.NewAdaptor()
	gpioPin := gpio.NewDirectPinDriver(beagleboneAdaptor, "P9_12")

	if err := beagleboneAdaptor.Connect(); err != nil {
		fmt.Println(err)
	}

	if err := gpioPin.DigitalWrite(byte(myStateFunction())); err != nil {
		fmt.Println(err)
	}
}

func myStateFunction() int { _ = "STUB: not implemented"; return 0 }
