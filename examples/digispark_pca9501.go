//go:build example
// +build example

package main

import (
	"fmt"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/i2c"
	"gobot.io/x/gobot/v2/platforms/digispark"
)

func main() {
	board := digispark.NewAdaptor()
	pca := i2c.NewPCA9501Driver(board, i2c.WithAddress(0x04))
	var addressMem uint8 = 0x00
	var valMemW uint8 = 0xFF
	var valMemR uint8
	var pin uint8 = 0
	var newPin uint8 = 0
	var pinState uint8 = 0
	var err error

	work := func() {
		gobot.Every(50*time.Millisecond, func() {

			addressMem--
			valMemW++
			err = pca.WriteEEPROM(addressMem, valMemW)
			if err != nil {
				fmt.Println("err MEMw:", err)
			}

			time.Sleep(5 * time.Millisecond)

			valMemR, err = pca.ReadEEPROM(addressMem)
			if err != nil {
				fmt.Println("err MEMr:", err)
			}
			if valMemW != valMemR {
				fmt.Printf("addr: %d valMemW: %d differ valMemR: %d\n", addressMem, valMemW, valMemR)
			}

			newPin = valMemR % 8

			if newPin != pin {
				pin = newPin
				fmt.Println("set Pin:", pin, "to:", pinState)
				err = pca.WriteGPIO(pin, pinState)
				if err != nil {
					fmt.Println("err GPIO:", err)
				}

				if pin >= 7 {
					if pinState == 0 {
						pinState = 1
					} else {
						pinState = 0
					}
				}
			}
		})
	}

	robot := gobot.NewRobot("rotatePinsI2c",
		[]gobot.Connection{board},
		[]gobot.Device{pca},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
