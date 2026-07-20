//go:build example
// +build example

package main

import (
	"fmt"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/i2c"
	"gobot.io/x/gobot/v2/platforms/asus/tinkerboard"
)

func main() {
	a := tinkerboard.NewAdaptor()
	bme280 := i2c.NewBME280Driver(a, i2c.WithAddress(0x76),
		i2c.WithBME280PressureOversampling(0x05),
		i2c.WithBME280TemperatureOversampling(0x02),
		i2c.WithBME280HumidityOversampling(0x01),
		i2c.WithBME280IIRFilter(0x05))

	work := func() {
		gobot.Every(2*time.Second, func() {
			t, e := bme280.Temperature()
			fmt.Println("Temperature [°C]", t)
			if e != nil {
				fmt.Println(e)
			}

			p, e := bme280.Pressure()
			fmt.Println("Pressure [Pa]", p)
			if e != nil {
				fmt.Println(e)
			}

			a, e := bme280.Altitude()
			fmt.Println("Altitude [m]", a)
			if e != nil {
				fmt.Println(e)
			}

			h, e := bme280.Humidity()
			fmt.Println("Humidity [%]", h)
			if e != nil {
				fmt.Println(e)
			}
			fmt.Println("-------------")
		})
	}

	robot := gobot.NewRobot("bme280bot",
		[]gobot.Connection{a},
		[]gobot.Device{bme280},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
