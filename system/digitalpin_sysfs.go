package system

import (
	"errors"

	"gobot.io/x/gobot/v2"
)

const (
	systemSysfsDebug = false

	gpioPath = "/sys/class/gpio"
)

var errNotExported = errors.New("pin has not been exported")

type digitalPinSysfs struct {
	*digitalPinConfig

	pin string
	sfa *sysfsFileAccess

	dirFile       *sysfsFile
	valFile       *sysfsFile
	activeLowFile *sysfsFile
}

func newDigitalPinSysfs(
	sfa *sysfsFileAccess,
	pin string,
	options ...func(gobot.DigitalPinOptioner) bool,
) *digitalPinSysfs {
	_ = "STUB: not implemented"
	return nil
}

func (d *digitalPinSysfs) ApplyOptions(options ...func(gobot.DigitalPinOptioner) bool) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *digitalPinSysfs) DirectionBehavior() string { _ = "STUB: not implemented"; return "" }

func (d *digitalPinSysfs) Export() error { _ = "STUB: not implemented"; return nil }

func (d *digitalPinSysfs) Unexport() error { _ = "STUB: not implemented"; return nil }

func (d *digitalPinSysfs) Write(b int) error { _ = "STUB: not implemented"; return nil }

func (d *digitalPinSysfs) Read() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *digitalPinSysfs) reconfigure() error { _ = "STUB: not implemented"; return nil }

func (d *digitalPinSysfs) writeDirectionWithInitialOutput() error {
	_ = "STUB: not implemented"
	return nil
}
