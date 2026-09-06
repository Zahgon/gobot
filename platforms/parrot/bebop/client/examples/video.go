//go:build example
// +build example

package main

import (
	"fmt"
	"io"
	"os/exec"
	"time"

	"gobot.io/x/gobot/v2/platforms/parrot/bebop/client"
)

func main() {
	bebop := client.New()

	if err := bebop.Connect(); err != nil {
		fmt.Println(err)
		return
	}

	if err := bebop.VideoEnable(true); err != nil {
		fmt.Println(err)
		return
	}

	if err := bebop.VideoStreamMode(0); err != nil {
		fmt.Println(err)
		return
	}

	ffmpeg := exec.Command("ffmpeg", "-i", "pipe:0", "http://localhost:8090/bebop.ffm")

	ffmpegErr, err := ffmpeg.StderrPipe()
	if err != nil {
		fmt.Println(err)
		return
	}

	ffmpegIn, err := ffmpeg.StdinPipe()
	if err != nil {
		fmt.Println(err)
		return
	}

	if err := ffmpeg.Start(); err != nil {
		fmt.Println(err)
		return
	}

	go func() {
		for {
			buf, err := io.ReadAll(ffmpegErr)
			if err != nil {
				fmt.Println(err)
			}
			if len(buf) > 0 {
				fmt.Println(string(buf))
			}
		}
	}()

	go func() {
		for {
			if _, err := ffmpegIn.Write(<-bebop.Video()); err != nil {
				fmt.Println(err)
			}
		}
	}()

	time.Sleep(99 * time.Second)
}
