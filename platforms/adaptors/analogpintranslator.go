package adaptors

import (
	"gobot.io/x/gobot/v2/system"
)

type AnalogPinDefinition struct {
	Path       string
	W          bool
	ReadBufLen uint16
}

type AnalogPinDefinitions map[string]AnalogPinDefinition

type AnalogPinTranslator struct {
	sys            *system.Accesser
	pinDefinitions AnalogPinDefinitions
}

func NewAnalogPinTranslator(sys *system.Accesser, pinDefinitions AnalogPinDefinitions) *AnalogPinTranslator {
	_ = "STUB: not implemented"
	return nil
}

func (pt *AnalogPinTranslator) Translate(id string) (string, bool, uint16, error) {
	_ = "STUB: not implemented"
	return "", false, 0, nil
}
