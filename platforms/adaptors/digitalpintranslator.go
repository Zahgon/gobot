package adaptors

import (
	"gobot.io/x/gobot/v2/system"
)

type CdevPin struct {
	Chip uint8
	Line uint8
}

type DigitalPinDefinition struct {
	Sysfs int
	Cdev  CdevPin
}

type DigitalPinDefinitions map[string]DigitalPinDefinition

type DigitalPinTranslator struct {
	sys            *system.Accesser
	pinDefinitions DigitalPinDefinitions
}

func NewDigitalPinTranslator(sys *system.Accesser, pinDefinitions DigitalPinDefinitions) *DigitalPinTranslator {
	_ = "STUB: not implemented"
	return nil
}

func (pt *DigitalPinTranslator) Translate(id string) (string, int, error) {
	_ = "STUB: not implemented"
	return "", 0, nil
}
