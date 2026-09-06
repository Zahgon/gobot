//go:build example
// +build example

//nolint:gosec // ok here
package main

import (
	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/api"
)

func NewSwarmBot(port string) *gobot.Robot { _ = "STUB: not implemented"; return nil }

func main() {
	manager := gobot.NewManager()
	api.NewAPI(manager).Start()

	spheros := []string{
		"/dev/rfcomm0",
		"/dev/rfcomm1",
		"/dev/rfcomm2",
		"/dev/rfcomm3",
	}

	for _, port := range spheros {
		manager.AddRobot(NewSwarmBot(port))
	}

	if err := manager.Start(); err != nil {
		panic(err)
	}
}
