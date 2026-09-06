//go:build example
// +build example

package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/hybridgroup/mjpeg"
	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/api"
	"gocv.io/x/gocv"
)

var (
	deviceID int
	err      error
	webcam   *gocv.VideoCapture
	stream   *mjpeg.Stream
)

func main() {

	deviceID := os.Args[1]

	manager := gobot.NewManager()

	a := api.NewAPI(manager)

	a.AddC3PIORoutes()

	a.StartWithoutDefaults()

	hello := manager.AddRobot(gobot.NewRobot("hello"))

	hello.AddCommand("hi_there", func(params map[string]interface{}) interface{} {
		return fmt.Sprintf("This command is attached to the robot %v", hello.Name)
	})

	webcam, err = gocv.OpenVideoCapture(deviceID)
	if err != nil {
		fmt.Printf("Error opening capture device: %v\n", deviceID)
		return
	}
	defer webcam.Close()

	stream = mjpeg.NewStream()
	http.Handle("/video", stream)

	go mjpegCapture()

	if err := manager.Start(); err != nil {
		panic(err)
	}
}

func mjpegCapture() { _ = "STUB: not implemented"; return }
