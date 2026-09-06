//go:build example
// +build example

package main

import (
	"fmt"
	"log"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/i2c"
	"gobot.io/x/gobot/v2/platforms/asus/tinkerboard"
)

func main() {
	board := tinkerboard.NewAdaptor()
	pcf := i2c.NewPCF8583Driver(board, i2c.WithBus(1), i2c.WithPCF8583Mode(i2c.PCF8583CtrlModeClock50))

	work := func() {
		currentTime := time.Now()
		log.Println(currentTime)

		if err := pcf.WriteTime(currentTime); err != nil {
			fmt.Println(err)
		}

		gobot.Every(10*time.Second, func() {
			if val, err := pcf.ReadTime(); err != nil {
				fmt.Println(err)
			} else {
				log.Printf("read Time: %v", val)
			}

			ramVal, err := pcf.ReadRAM(uint8(0))
			if err != nil {
				fmt.Println(err)
			} else {
				log.Printf("read RAM: %v", ramVal)
				ramVal++
			}
			if err := pcf.WriteRAM(uint8(0), ramVal); err != nil {
				fmt.Println(err)
			}
		})
	}

	robot := gobot.NewRobot("pcfBot",
		[]gobot.Connection{board},
		[]gobot.Device{pcf},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
