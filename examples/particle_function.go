//go:build example
// +build example

package main

import (
	"fmt"
	"os"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/platforms/particle"
)

func main() {
	core := particle.NewAdaptor(os.Args[1], os.Args[2])

	work := func() {
		if result, err := core.Function("brew", "202,230"); err != nil {
			fmt.Println(err)
		} else {
			fmt.Println("result from \"brew\":", result)
		}
	}

	robot := gobot.NewRobot("spark",
		[]gobot.Connection{core},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
