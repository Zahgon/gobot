package adaptors

import (
	"gobot.io/x/gobot/v2/system"
)

const (
	piBlasterPath        = "/dev/pi-blaster"
	piBlasterMinDutyNano = 10000
)

type piBlasterPWMPin struct {
	sys    *system.Accesser
	pin    string
	dc     uint32
	period uint32
}

func newPiBlasterPWMPin(sys *system.Accesser, pinNo int) *piBlasterPWMPin {
	_ = "STUB: not implemented"
	return nil
}

func (p *piBlasterPWMPin) Export() error { _ = "STUB: not implemented"; return nil }

func (p *piBlasterPWMPin) Unexport() error { _ = "STUB: not implemented"; return nil }

func (p *piBlasterPWMPin) Enabled() (bool, error) { _ = "STUB: not implemented"; return false, nil }

func (p *piBlasterPWMPin) SetEnabled(e bool) error { _ = "STUB: not implemented"; return nil }

func (p *piBlasterPWMPin) Polarity() (bool, error) { _ = "STUB: not implemented"; return false, nil }

func (p *piBlasterPWMPin) SetPolarity(bool) error { _ = "STUB: not implemented"; return nil }

func (p *piBlasterPWMPin) Period() (uint32, error) { _ = "STUB: not implemented"; return 0, nil }

func (p *piBlasterPWMPin) SetPeriod(period uint32) error { _ = "STUB: not implemented"; return nil }

func (p *piBlasterPWMPin) DutyCycle() (uint32, error) { _ = "STUB: not implemented"; return 0, nil }

func (p *piBlasterPWMPin) SetDutyCycle(dutyNanos uint32) error {
	_ = "STUB: not implemented"
	return nil
}

func (p *piBlasterPWMPin) writeValue(data string) error { _ = "STUB: not implemented"; return nil }

//nolint:staticcheck // for historical reasons
