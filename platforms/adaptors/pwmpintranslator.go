package adaptors

import (
	"gobot.io/x/gobot/v2/system"
)

type PWMPinDefinition struct {
	Dir       string
	DirRegexp string
	Channel   int
}

type PWMPinDefinitions map[string]PWMPinDefinition

type PWMPinTranslator struct {
	sys            *system.Accesser
	pinDefinitions PWMPinDefinitions
}

func NewPWMPinTranslator(sys *system.Accesser, pinDefinitions PWMPinDefinitions) *PWMPinTranslator {
	_ = "STUB: not implemented"
	return nil
}

func (pt *PWMPinTranslator) Translate(id string) (string, int, error) {
	_ = "STUB: not implemented"
	return "", 0, nil
}

func (p PWMPinDefinition) FindPWMDir(sys *system.Accesser) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
