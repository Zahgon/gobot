package system

import (
	"gobot.io/x/gobot/v2"
)

type sysfsDigitalPinAccess struct {
	sfa *sysfsFileAccess
}

type cdevDigitalPinAccess struct {
	fs    filesystem
	chips []string
}

func (dpa *sysfsDigitalPinAccess) isType(accesserType digitalPinAccesserType) bool {
	_ = "STUB: not implemented"
	return false
}

func (dpa *sysfsDigitalPinAccess) isSupported() bool { _ = "STUB: not implemented"; return false }

func (dpa *sysfsDigitalPinAccess) createPin(chip string, pin int,
	o ...func(gobot.DigitalPinOptioner) bool,
) gobot.DigitalPinner {
	_ = "STUB: not implemented"
	return *new(gobot.DigitalPinner)
}

func (dpa *sysfsDigitalPinAccess) setFs(fs filesystem) { _ = "STUB: not implemented"; return }

func (dpa *cdevDigitalPinAccess) isType(accesserType digitalPinAccesserType) bool {
	_ = "STUB: not implemented"
	return false
}

func (dpa *cdevDigitalPinAccess) isSupported() bool { _ = "STUB: not implemented"; return false }

func (dpa *cdevDigitalPinAccess) createPin(chip string, pin int,
	o ...func(gobot.DigitalPinOptioner) bool,
) gobot.DigitalPinner {
	_ = "STUB: not implemented"
	return *new(gobot.DigitalPinner)
}

func (dpa *cdevDigitalPinAccess) setFs(fs filesystem) { _ = "STUB: not implemented"; return }
