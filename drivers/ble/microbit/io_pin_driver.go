package microbit

import (
	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/ble"
)

const (
	pinDataChara     = "e95d8d00251d470aa062fa1922dfa9a8"
	pinADConfigChara = "e95d5899251d470aa062fa1922dfa9a8"
	pinIOConfigChara = "e95db9fe251d470aa062fa1922dfa9a8"
)

type IOPinDriver struct {
	*ble.Driver
	gobot.Eventer

	adMask int
	ioMask int
}

type pinData struct {
	pin   uint8
	value uint8
}

func NewIOPinDriver(a gobot.BLEConnector, opts ...ble.OptionApplier) *IOPinDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *IOPinDriver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *IOPinDriver) WritePinData(pin string, data byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *IOPinDriver) ReadPinADConfig() (int, error) { _ = "STUB: not implemented"; return 0, nil }

//nolint:gosec // ok here

func (d *IOPinDriver) WritePinADConfig(config int) error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

func (d *IOPinDriver) ReadPinIOConfig() (int, error) { _ = "STUB: not implemented"; return 0, nil }

//nolint:gosec // ok here

func (d *IOPinDriver) WritePinIOConfig(config int) error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

func (d *IOPinDriver) DigitalRead(pin string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *IOPinDriver) DigitalWrite(pin string, level byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *IOPinDriver) AnalogRead(pin string) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *IOPinDriver) ensureDigital(pin int) error {
	_ = "STUB: not implemented"
	//nolint:gosec // TODO: fix later
	return nil
}

func (d *IOPinDriver) ensureAnalog(pin int) error {
	_ = "STUB: not implemented"
	//nolint:gosec // TODO: fix later
	return nil
}

func (d *IOPinDriver) ensureInput(pin int) error {
	_ = "STUB: not implemented"
	//nolint:gosec // TODO: fix later
	return nil
}

func (d *IOPinDriver) ensureOutput(pin int) error {
	_ = "STUB: not implemented"
	//nolint:gosec // TODO: fix later
	return nil
}

//nolint:gosec // TODO: fix later

func (d *IOPinDriver) readAllPinData() ([]pinData, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func validatedPin(pin string) (int, error) { _ = "STUB: not implemented"; return 0, nil }
