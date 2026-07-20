//go:build example
// +build example

package main

import (
	"fmt"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/spi"
	"gobot.io/x/gobot/v2/platforms/asus/tinkerboard"
)

func main() {
	a := tinkerboard.NewAdaptor()
	d := spi.NewMFRC522Driver(a, spi.WithBusNumber(2))

	wasCardDetected := false
	const textToCard = "Hello RFID user!\nThis text was written to card."

	work := func() {
		if err := d.PrintReaderVersion(); err != nil {
			fmt.Println("get version err:", err)
		}

		gobot.Every(2*time.Second, func() {
			if !wasCardDetected {
				fmt.Println("\n+++ poll for card +++")
				if err := d.IsCardPresent(); err != nil {
					fmt.Println("no card found")
				} else {
					fmt.Println("\n+++ write card +++")
					err := d.WriteText(textToCard)
					if err != nil {
						fmt.Println("write err:", err)
					}
					wasCardDetected = true
				}
			} else {
				fmt.Println("\n+++ read card +++")
				text, err := d.ReadText()
				if err != nil {
					fmt.Println("read err:", err)
					wasCardDetected = false
				} else {
					fmt.Printf("-- start text --\n%s\n-- end  text --\n", text)
				}
			}
		})
	}

	robot := gobot.NewRobot("spiBot",
		[]gobot.Connection{a},
		[]gobot.Device{d},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
