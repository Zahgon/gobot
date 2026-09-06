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

func CCS811BootData(a *i2c.CCS811Driver) { _ = "STUB: not implemented"; return }

func main() {
	r := raspi.NewAdaptor()
	ccs811Driver := i2c.NewCCS811Driver(r)

	work := func() {
		CCS811BootData(ccs811Driver)
		gobot.Every(1*time.Second, func() {
			s, err := ccs811Driver.GetStatus()
			if err != nil {
				fmt.Printf("Error fetching data from the status register: %+v\n", err.Error())
			}
			fmt.Printf("Status %+v \n", s)

			hd, err := ccs811Driver.HasData()
			if err != nil {
				fmt.Printf("Error fetching data from the status register: %+v\n", err.Error())
			}

			if hd {
				ec02, tv0C, _ := ccs811Driver.GetGasData()
				fmt.Printf("Gas Data - eco2: %+v, tvoc: %+v \n", ec02, tv0C)

				temp, _ := ccs811Driver.GetTemperature()
				fmt.Printf("Temperature %+v \n\n", temp)
			} else {
				fmt.Println("New data is not available")
			}
		})
	}

	robot := gobot.NewRobot("adaFruitBot",
		[]gobot.Connection{r},
		[]gobot.Device{ccs811Driver},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
