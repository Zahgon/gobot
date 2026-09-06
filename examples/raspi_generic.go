//go:build example
// +build example

package main

import (
	"fmt"
	"reflect"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/i2c"
	"gobot.io/x/gobot/v2/platforms/raspi"
)

func main() {
	const (
		defaultAddress = 0x7F
		myAddress      = 0x44
		eepromAddr     = uint8(0x02)
		dataLen        = 7
		write          = true
		read           = true
	)

	board := raspi.NewAdaptor()
	drv := i2c.NewGenericDriver(board, "PCA9501-EEPROM", defaultAddress, i2c.WithAddress(myAddress))

	var valWr uint8 = 0x09
	var err error

	wData := make([]byte, dataLen)
	rData := make([]byte, dataLen)

	work := func() {
		gobot.Every(500*time.Millisecond, func() {

			valWr++

			if write {
				for i := range wData {
					wData[i] = byte(i) + valWr
				}
				err = drv.WriteBlockData(eepromAddr, wData)
				if err != nil {
					fmt.Println("err write:", err)
				} else if read != write {
					fmt.Printf("EEPROM addr: %d, wr: %v\n", eepromAddr, wData)
				}
			}

			time.Sleep(10 * time.Millisecond)

			if read {
				err = drv.ReadBlockData(eepromAddr, rData)
				if err != nil {
					fmt.Println("err read:", err)
				} else if read != write {
					fmt.Printf("EEPROM addr: %d, rd: %v\n", eepromAddr, rData)
				}
			}

			if read && write {
				if reflect.DeepEqual(wData, rData) {
					fmt.Printf("EEPROM addr: %d equal: %v\n", eepromAddr, rData)
				} else {
					fmt.Printf("EEPROM addr: %d wr: %v differ rd: %v\n", eepromAddr, wData, rData)
				}
			}
		})
	}

	robot := gobot.NewRobot("genericDriverI2c",
		[]gobot.Connection{board},
		[]gobot.Device{drv},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
