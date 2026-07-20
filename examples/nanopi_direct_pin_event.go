//go:build example
// +build example

package main

import (
	"fmt"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/platforms/friendlyelec/nanopi"
	"gobot.io/x/gobot/v2/system"
)

const (
	inPinNum          = "22"
	outPinNum         = "23"
	outPinInvertedNum = "24"
	debounceTime      = 2 * time.Second
)

var (
	outPin         gobot.DigitalPinner
	outPinInverted gobot.DigitalPinner
)

func main() {
	board := nanopi.NewNeoAdaptor()

	work := func() {
		inPin, err := board.DigitalPin(inPinNum)
		if err != nil {
			fmt.Println(err)
		}
		if err := inPin.ApplyOptions(system.WithPinDirectionInput(), system.WithPinPullUp(),
			system.WithPinDebounce(debounceTime), system.WithPinEventOnBothEdges(buttonEventHandler)); err != nil {
			fmt.Println(err)
		}

		outPin, err = board.DigitalPin(outPinNum)
		if err != nil {
			fmt.Println(err)
		}
		if err := outPin.ApplyOptions(system.WithPinDirectionOutput(1), system.WithPinOpenDrain()); err != nil {
			fmt.Println(err)
		}

		outPinInverted, err = board.DigitalPin(outPinInvertedNum)
		if err != nil {
			fmt.Println(err)
		}
		if err := outPinInverted.ApplyOptions(system.WithPinActiveLow(), system.WithPinDirectionOutput(1),
			system.WithPinOpenDrain()); err != nil {
			fmt.Println(err)
		}

		fmt.Printf("\nPlease press and hold the button for at least %s\n", debounceTime)
	}

	robot := gobot.NewRobot("pinEdgeBot",
		[]gobot.Connection{board},
		[]gobot.Device{},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}

func buttonEventHandler(offset int, t time.Duration, et string, sn uint32, lsn uint32) {
	_ = "STUB: not implemented"
	return
}
