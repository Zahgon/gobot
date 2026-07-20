//go:build example
// +build example

package main

import (
	"fmt"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/i2c"
	"gobot.io/x/gobot/v2/platforms/raspi"
)

func main() {
	r := raspi.NewAdaptor()

	adaFruit := i2c.NewAdafruit2348Driver(r)

	work := func() {
		gobot.Every(5*time.Second, func() {
			motor := 0
			if err := adafruitStepperMotorRunner(adaFruit, motor); err != nil {
				fmt.Println(err)
			}
		})
	}

	robot := gobot.NewRobot("adaFruitBot",
		[]gobot.Connection{r},
		[]gobot.Device{adaFruit},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}

func adafruitStepperMotorRunner(a *i2c.Adafruit2348Driver, motor int) error {
	_ = "STUB: not implemented"
	return nil
}
