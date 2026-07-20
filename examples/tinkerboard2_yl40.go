//go:build example
// +build example

package main

import (
	"fmt"
	"log"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/i2c"
	"gobot.io/x/gobot/v2/platforms/asus/tinkerboard2"
)

func main() {

	board := tinkerboard2.NewAdaptor()
	yl := i2c.NewYL40Driver(board, i2c.WithBus(7))

	work := func() {

		writeVal, _ := yl.AOUT()

		gobot.Every(1000*time.Millisecond, func() {
			if err := yl.Write(writeVal); err != nil {
				fmt.Println(err)
			} else {
				log.Printf(" %.1f V written", writeVal)
				writeVal = writeVal + 0.1
				if writeVal > 3.3 {
					writeVal = 0
				}
			}

			if brightness, err := yl.ReadBrightness(); err != nil {
				fmt.Println(err)
			} else {
				log.Printf("Brightness: %.0f [0..1000]", brightness)
			}

			if temperature, err := yl.ReadTemperature(); err != nil {
				fmt.Println(err)
			} else {
				log.Printf("Temperature: %.1f °C", temperature)
			}

			if ain2, err := yl.ReadAIN2(); err != nil {
				fmt.Println(err)
			} else {
				log.Printf("Read back AOUT: %.1f [0..3.3]", ain2)
			}

			if potiState, err := yl.ReadPotentiometer(); err != nil {
				fmt.Println(err)
			} else {
				log.Printf("Resistor: %.0f %% [-100..+100]", potiState)
			}
		})
	}

	robot := gobot.NewRobot("yl40Bot",
		[]gobot.Connection{board},
		[]gobot.Device{yl},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
