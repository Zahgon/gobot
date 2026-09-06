//go:build example
// +build example

//nolint:gosec // ok here
package main

import (
	"fmt"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/i2c"
	"gobot.io/x/gobot/v2/platforms/raspi"
)

const (
	servoMin = 150

	servoMax = 700

	maxDegree = 180

	degIncrease = 10
	yawDeg      = 90
)

func main() {
	r := raspi.NewAdaptor()

	stackedHatAddr := 0x41

	adaFruit := i2c.NewAdafruit2327Driver(r, i2c.WithAddress(stackedHatAddr))

	work := func() {
		gobot.Every(5*time.Second, func() {
			if err := adafruitServoMotorRunner(adaFruit); err != nil {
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

func adafruitServoMotorRunner(a *i2c.Adafruit2327Driver) error {
	_ = "STUB: not implemented"
	return nil
}

func degree2pulse(deg int) int32 { _ = "STUB: not implemented"; return 0 }
