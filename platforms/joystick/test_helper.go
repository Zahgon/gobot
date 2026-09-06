package joystick

import js "github.com/0xcafed00d/joystick"

type testJoystick struct {
	axisCount   int
	buttonCount int
}

func (t *testJoystick) Close()           { _ = "STUB: not implemented"; return }
func (t *testJoystick) ID() int          { _ = "STUB: not implemented"; return 0 }
func (t *testJoystick) ButtonCount() int { _ = "STUB: not implemented"; return 0 }
func (t *testJoystick) AxisCount() int   { _ = "STUB: not implemented"; return 0 }
func (t *testJoystick) Name() string     { _ = "STUB: not implemented"; return "" }
func (t *testJoystick) Read() (js.State, error) {
	_ = "STUB: not implemented"
	return *new(js.State), nil
}
