//go:build example
// +build example

package main

import (
	"os"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/gpio"
	"gobot.io/x/gobot/v2/platforms/firmata"
)

type TravisResponse struct {
	ID                  int    `json:"id"`
	Slug                string `json:"slug"`
	Description         string `json:"description"`
	PublicKey           string `json:"public_key"`
	LastBuildID         int    `json:"last_build_id"`
	LastBuildNumber     string `json:"last_build_number"`
	LastBuildStatus     int    `json:"last_build_status"`
	LastBuildResult     int    `json:"last_build_result"`
	LastBuildDuration   int    `json:"last_build_duration"`
	LastBuildLanguage   string `json:"last_build_language"`
	LastBuildStartedAt  string `json:"last_build_started_at"`
	LastBuildFinishedAt string `json:"last_build_finished_at"`
}

func turnOn(robot *gobot.Robot, device string) { _ = "STUB: not implemented"; return }

func resetLeds(robot *gobot.Robot) { _ = "STUB: not implemented"; return }

func checkTravis(robot *gobot.Robot) { _ = "STUB: not implemented"; return }

func main() {
	manager := gobot.NewManager()
	firmataAdaptor := firmata.NewAdaptor(os.Args[1])
	red := gpio.NewLedDriver(firmataAdaptor, "7", gpio.WithName("red"))
	green := gpio.NewLedDriver(firmataAdaptor, "6", gpio.WithName("green"))
	blue := gpio.NewLedDriver(firmataAdaptor, "5", gpio.WithName("blue"))

	work := func() {
		checkTravis(manager.Robot("travis"))
		gobot.Every(10*time.Second, func() {
			checkTravis(manager.Robot("travis"))
		})
	}

	robot := gobot.NewRobot("travis",
		[]gobot.Connection{firmataAdaptor},
		[]gobot.Device{red, green, blue},
		work,
	)

	manager.AddRobot(robot)
	if err := manager.Start(); err != nil {
		panic(err)
	}
}
