//go:build example
// +build example

package main

import (
	"fmt"
	"strconv"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/i2c"
	"gobot.io/x/gobot/v2/platforms/digispark"
)

func main() {
	const (
		defaultAddress = 0x7F
		myAddress      = 0x44
	)
	board := digispark.NewAdaptor()
	drv := i2c.NewDriver(board, "PCA9501-EEPROM", defaultAddress, i2c.WithAddress(myAddress))
	var eepromAddr uint8 = 0x00
	var register string
	var valWr uint8 = 0xFF
	var valRd int
	var err error

	work := func() {
		gobot.Every(50*time.Millisecond, func() {

			eepromAddr--
			valWr++
			register = strconv.Itoa(int(eepromAddr))
			err = drv.Write(register, int(valWr))
			if err != nil {
				fmt.Println("err write:", err)
			}

			time.Sleep(5 * time.Millisecond)

			valRd, err = drv.Read(register)
			if err != nil {
				fmt.Println("err read:", err)
			}
			if int(valWr) != valRd {
				fmt.Printf("addr: %d wr: %d differ rd: %d\n", eepromAddr, valWr, valRd)
			}

			if eepromAddr%10 == 0 {
				fmt.Printf("addr: %d, wr: %d rd: %d\n", eepromAddr, valWr, valRd)
			}
		})
	}

	robot := gobot.NewRobot("simpleDriverI2c",
		[]gobot.Connection{board},
		[]gobot.Device{drv},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
