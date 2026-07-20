package system

import (
	"gobot.io/x/gobot/v2"
)

type simulateErrors struct {
	applyOption bool
	export      bool
	write       bool
	read        bool
	unexport    bool
}

type mockDigitalPinAccess struct {
	underlyingDigitalPinAccess digitalPinAccesser
	values                     map[string][]int
	simulateErrors             map[string]simulateErrors
	pins                       map[string]*digitalPinMock
}

type digitalPinMock struct {
	chip           string
	pin            int
	appliedOptions int
	exported       int
	written        []int
	values         []int
	readIdx        int
	simulateErrors simulateErrors
}

func newMockDigitalPinAccess(underlyingDigitalPinAccess digitalPinAccesser) *mockDigitalPinAccess {
	_ = "STUB: not implemented"
	return nil
}

func (dpa *mockDigitalPinAccess) isType(accesserType digitalPinAccesserType) bool {
	_ = "STUB: not implemented"
	return false
}

func (dpa *mockDigitalPinAccess) isSupported() bool { _ = "STUB: not implemented"; return false }

func (dpa *mockDigitalPinAccess) createPin(chip string, pin int,
	o ...func(gobot.DigitalPinOptioner) bool,
) gobot.DigitalPinner {
	_ = "STUB: not implemented"
	return *new(gobot.DigitalPinner)
}

func (dpa *mockDigitalPinAccess) setFs(fs filesystem) { _ = "STUB: not implemented"; return }

func (dpa *mockDigitalPinAccess) DigitalPin(id string) (gobot.DigitalPinner, error) {
	_ = "STUB: not implemented"
	return *new(gobot.DigitalPinner), nil
}

func (dpa *mockDigitalPinAccess) AppliedOptions(chip, pin string) int {
	_ = "STUB: not implemented"
	return 0
}

func (dpa *mockDigitalPinAccess) Written(chip, pin string) []int {
	_ = "STUB: not implemented"
	return nil
}

func (dpa *mockDigitalPinAccess) Exported(chip, pin string) int {
	_ = "STUB: not implemented"
	return 0
}

func (dpa *mockDigitalPinAccess) UseValues(chip, pin string, values []int) {
	_ = "STUB: not implemented"
	return
}

func (dpa *mockDigitalPinAccess) UseUnexportError(chip, pin string) {
	_ = "STUB: not implemented"
	return
}

func (dp *digitalPinMock) ApplyOptions(options ...func(gobot.DigitalPinOptioner) bool) error {
	_ = "STUB: not implemented"
	return nil
}

func (dp *digitalPinMock) DirectionBehavior() string { _ = "STUB: not implemented"; return "" }

func (dp *digitalPinMock) Write(b int) error { _ = "STUB: not implemented"; return nil }

func (dp *digitalPinMock) Read() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (dp *digitalPinMock) Export() error { _ = "STUB: not implemented"; return nil }

func (dp *digitalPinMock) Unexport() error { _ = "STUB: not implemented"; return nil }

func getDigitalPinMockKey(chip, pin string) string { _ = "STUB: not implemented"; return "" }
