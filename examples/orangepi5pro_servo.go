//go:build example
// +build example

package main

import (
	"fmt"
	"log"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/gpio"
	"gobot.io/x/gobot/v2/platforms/adaptors"
	"gobot.io/x/gobot/v2/platforms/orangepi/orangepi5pro"
)

func main() {
	const (
		pwmPin = "7"
		wait   = 3 * time.Second

		fiftyHzNanos = 20 * 1000 * 1000
	)

	adaptor := orangepi5pro.NewAdaptor(
		adaptors.WithPWMDefaultPeriodForPin(pwmPin, fiftyHzNanos),
		adaptors.WithPWMServoDutyCycleRangeForPin(pwmPin, 500*time.Microsecond, 2500*time.Microsecond),
		adaptors.WithPWMServoAngleRangeForPin(pwmPin, 0, 180),
	)
	servo := gpio.NewServoDriver(adaptor, pwmPin)

	work := func() {
		fmt.Printf("first move to minimal position for %s...\n", wait)
		if err := servo.ToMin(); err != nil {
			log.Println(err)
		}

		time.Sleep(wait)

		fmt.Printf("second move to center position for %s...\n", wait)
		if err := servo.ToCenter(); err != nil {
			log.Println(err)
		}

		time.Sleep(wait)

		fmt.Printf("third move to maximal position for %s...\n", wait)
		if err := servo.ToMax(); err != nil {
			log.Println(err)
		}

		time.Sleep(wait)

		fmt.Println("finally move 0-180° (or what your servo do for the new mapping) and back forever...")
		angle := 0
		fadeAmount := 45

		gobot.Every(time.Second, func() {
			if err := servo.Move(byte(angle)); err != nil {
				log.Println(err)
			}
			angle = angle + fadeAmount
			if angle < 0 || angle > 180 {
				if angle < 0 {
					angle = 0
				}
				if angle > 180 {
					angle = 180
				}

				fadeAmount = -fadeAmount
				angle = angle + fadeAmount
			}
		})
	}

	robot := gobot.NewRobot("motorBot",
		[]gobot.Connection{adaptor},
		[]gobot.Device{servo},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
