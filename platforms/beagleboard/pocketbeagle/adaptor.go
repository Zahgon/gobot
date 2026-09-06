package pocketbeagle

import (
	"gobot.io/x/gobot/v2/platforms/beagleboard/beaglebone"
	"gobot.io/x/gobot/v2/system"
)

const pwmPeriodDefault = 500000

type PocketBeagleAdaptor struct {
	*beaglebone.Adaptor

	sys *system.Accesser
}

func NewAdaptor(opts ...interface{}) *PocketBeagleAdaptor { _ = "STUB: not implemented"; return nil }

func (a *PocketBeagleAdaptor) getTranslateAndMuxDigitalPinFunc(
	digitalPinTranslate func(id string) (string, int, error),
) func(id string) (string, int, error) {
	_ = "STUB: not implemented"
	return nil
}

func (a *PocketBeagleAdaptor) getTranslateAndMuxPWMPinFunc(
	pwmPinTranslate func(id string) (string, int, error),
) func(id string) (string, int, error) {
	_ = "STUB: not implemented"
	return nil
}

func (a *PocketBeagleAdaptor) muxPin(pin, cmd string) error { _ = "STUB: not implemented"; return nil }

//nolint:staticcheck // for historical reasons
