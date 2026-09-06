//go:build example
// +build example

package main

import (
	"fmt"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/platforms/joystick"
)

func main() {
	joystickAdaptor := joystick.NewAdaptor("0")
	joystick := joystick.NewDriver(joystickAdaptor, joystick.XboxOne)

	work := func() {

		_ = joystick.On(joystick.Event("start_press"), func(data interface{}) {
			fmt.Println("start_press")
		})
		_ = joystick.On(joystick.Event("start_release"), func(data interface{}) {
			fmt.Println("start_release")
		})

		_ = joystick.On(joystick.Event("back_press"), func(data interface{}) {
			fmt.Println("back_press")
		})
		_ = joystick.On(joystick.Event("back_release"), func(data interface{}) {
			fmt.Println("back_release")
		})

		_ = joystick.On(joystick.Event("a_press"), func(data interface{}) {
			fmt.Println("a_press")
		})
		_ = joystick.On(joystick.Event("a_release"), func(data interface{}) {
			fmt.Println("a_release")
		})

		_ = joystick.On(joystick.Event("b_press"), func(data interface{}) {
			fmt.Println("b_press")
		})
		_ = joystick.On(joystick.Event("b_release"), func(data interface{}) {
			fmt.Println("b_release")
		})

		_ = joystick.On(joystick.Event("x_press"), func(data interface{}) {
			fmt.Println("x_press")
		})
		_ = joystick.On(joystick.Event("x_release"), func(data interface{}) {
			fmt.Println("x_release")
		})

		_ = joystick.On(joystick.Event("y_press"), func(data interface{}) {
			fmt.Println("y_press")
		})
		_ = joystick.On(joystick.Event("y_release"), func(data interface{}) {
			fmt.Println("y_release")
		})

		_ = joystick.On(joystick.Event("up_press"), func(data interface{}) {
			fmt.Println("up_press", data)
		})
		_ = joystick.On(joystick.Event("up_release"), func(data interface{}) {
			fmt.Println("up_release", data)
		})

		_ = joystick.On(joystick.Event("down_press"), func(data interface{}) {
			fmt.Println("down_press")
		})
		_ = joystick.On(joystick.Event("down_release"), func(data interface{}) {
			fmt.Println("down_release")
		})

		_ = joystick.On(joystick.Event("left_press"), func(data interface{}) {
			fmt.Println("left_press")
		})
		_ = joystick.On(joystick.Event("left_release"), func(data interface{}) {
			fmt.Println("left_release")
		})

		_ = joystick.On(joystick.Event("right_press"), func(data interface{}) {
			fmt.Println("right_press")
		})
		_ = joystick.On(joystick.Event("right_release"), func(data interface{}) {
			fmt.Println("right_release")
		})

		_ = joystick.On(joystick.Event("rt"), func(data interface{}) {
			fmt.Println("rt", data)
		})

		_ = joystick.On(joystick.Event("lt"), func(data interface{}) {
			fmt.Println("lt", data)
		})

		_ = joystick.On(joystick.Event("lb_press"), func(data interface{}) {
			fmt.Println("lb_press")
		})
		_ = joystick.On(joystick.Event("lb_release"), func(data interface{}) {
			fmt.Println("lb_release")
		})

		_ = joystick.On(joystick.Event("rb_press"), func(data interface{}) {
			fmt.Println("rb_press")
		})
		_ = joystick.On(joystick.Event("rb_release"), func(data interface{}) {
			fmt.Println("rb_release")
		})

		_ = joystick.On(joystick.Event("right_x"), func(data interface{}) {
			fmt.Println("right_x", data)
		})

		_ = joystick.On(joystick.Event("right_y"), func(data interface{}) {
			fmt.Println("right_y", data)
		})

		_ = joystick.On(joystick.Event("right_stick_press"), func(data interface{}) {
			fmt.Println("right_stick_press")
		})
		_ = joystick.On(joystick.Event("right_stick_release"), func(data interface{}) {
			fmt.Println("right_stick_release")
		})

		_ = joystick.On(joystick.Event("left_x"), func(data interface{}) {
			fmt.Println("left_x", data)
		})

		_ = joystick.On(joystick.Event("left_y"), func(data interface{}) {
			fmt.Println("left_y", data)
		})

		_ = joystick.On(joystick.Event("left_stick_press"), func(data interface{}) {
			fmt.Println("left_stick_press")
		})
		_ = joystick.On(joystick.Event("left_stick_release"), func(data interface{}) {
			fmt.Println("left_stick_release")
		})
	}

	robot := gobot.NewRobot("joystickBot",
		[]gobot.Connection{joystickAdaptor},
		[]gobot.Device{joystick},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
