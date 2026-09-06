//go:build example
// +build example

package main

import (
	"fmt"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/i2c"
	"gobot.io/x/gobot/v2/platforms/friendlyelec/nanopi"
)

func main() {
	board := nanopi.NewNeoAdaptor()
	pca := i2c.NewPCA953xDriver(board, i2c.WithAddress(0x63))

	led := uint8(0)
	wVal := uint8(1)
	rVal := uint8(0)

	work := func() {

		initialize(pca, 5, 1)

		gobot.Every(2000*time.Millisecond, func() {
			fmt.Printf("set LED%d output to %d", led, wVal)
			err := pca.WriteGPIO(led, wVal)
			if err != nil {
				fmt.Println("errW:", err)
			}

			rVal, err = pca.ReadGPIO(led)
			if err != nil {
				fmt.Println("errR:", err)
			}
			if rVal == 0 {
				fmt.Printf(" - LED%d is ON\n", led)
			} else {
				fmt.Printf(" - LED%d is OFF\n", led)
			}

			led = led + 1
			if led > 1 {
				led = 0
				if wVal == 1 {
					wVal = 0
				} else {
					wVal = 1
				}
			}
		})
	}

	robot := gobot.NewRobot("ledI2c",
		[]gobot.Connection{board},
		[]gobot.Device{pca},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}

func initialize(pca *i2c.PCA953xDriver, led2FrequHz float32, led3FrequHz float32) {
	_ = "STUB: not implemented"
	return
}
