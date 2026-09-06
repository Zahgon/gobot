//go:build example
// +build example

package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/gpio"
	"gobot.io/x/gobot/v2/platforms/asus/tinkerboard"
)

func main() {
	const (
		triggerOutput = "7"
		echoInput     = "22"
	)

	const pollEdgeDetection = true
	opts := []interface{}{}
	if pollEdgeDetection {
		opts = append(opts, gpio.WithHCSR04UseEdgePolling())
	}

	a := tinkerboard.NewAdaptor()
	hcsr04 := gpio.NewHCSR04Driver(a, triggerOutput, echoInput, opts...)

	work := func() {
		if pollEdgeDetection {
			fmt.Println("Please note that measurements are CPU consuming and will be more inaccurate with this setting.")
			fmt.Println("After startup the system is under load and the measurement is very inaccurate, so wait a bit...")
			time.Sleep(2000 * time.Millisecond)
		}

		if err := hcsr04.StartDistanceMonitor(); err != nil {
			log.Fatal(err)
		}

		if v, err := hcsr04.MeasureDistance(); err != nil {
			log.Fatal(err)
		} else {
			fmt.Printf("first single shot done: %5.3f m\n", v)
		}

		ticker := gobot.Every(1*time.Second, func() {
			fmt.Printf("continuous measurement: %5.3f m\n", hcsr04.Distance())
		})

		gobot.After(5*time.Second, func() {
			if err := hcsr04.StopDistanceMonitor(); err != nil {
				log.Fatal(err)
			}
			ticker.Stop()
		})

		gobot.After(7*time.Second, func() {

			if v, err := hcsr04.MeasureDistance(); err != nil {
				log.Fatal(err)
			} else {
				fmt.Printf("second single shot done: %5.3f m\n", v)
			}

			if err := hcsr04.Halt(); err != nil {
				log.Println(err)
			}
			if err := a.Finalize(); err != nil {
				log.Println(err)
			}
			os.Exit(0)
		})
	}

	robot := gobot.NewRobot("distanceBot",
		[]gobot.Connection{a},
		[]gobot.Device{hcsr04},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
