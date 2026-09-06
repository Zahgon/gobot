//go:build example
// +build example

package main

import (
	"fmt"
	"os/exec"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/platforms/dji/tello"
)

func main() {
	drone := tello.NewDriver("8890")

	mplayer := exec.Command("mplayer", "-fps", "60", "-")
	mplayerIn, _ := mplayer.StdinPipe()
	if err := mplayer.Start(); err != nil {
		fmt.Println(err)
		return
	}

	work := func() {
		_ = drone.On(tello.ConnectedEvent, func(data interface{}) {
			fmt.Println("Connected")
			if err := drone.StartVideo(); err != nil {
				fmt.Println(err)
			}
			if err := drone.SetVideoEncoderRate(tello.VideoBitRateAuto); err != nil {
				fmt.Println(err)
			}
			gobot.Every(100*time.Millisecond, func() {
				if err := drone.StartVideo(); err != nil {
					fmt.Println(err)
				}
			})
		})

		_ = drone.On(tello.VideoFrameEvent, func(data interface{}) {
			pkt := data.([]byte)
			if _, err := mplayerIn.Write(pkt); err != nil {
				fmt.Println(err)
			}
		})
	}

	robot := gobot.NewRobot("tello",
		[]gobot.Connection{},
		[]gobot.Device{drone},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
