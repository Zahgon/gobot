//go:build example
// +build example

//nolint:gosec // ok here
package main

import (
	"os"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/api"
)

func NewSwarmBot(port string) *gobot.Robot { _ = "STUB: not implemented"; return nil }

func main() {
	manager := gobot.NewManager()
	api.NewAPI(manager).Start()

	for _, port := range os.Args[1:] {
		bot := NewSwarmBot(port)
		manager.AddRobot(bot)
	}

	if err := manager.Start(); err != nil {
		panic(err)
	}
}
