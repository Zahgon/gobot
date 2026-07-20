package system

const pwmDebug = false

const (
	pwmPinErrorPattern    = "%s() failed for id %s with %v"   //nolint:gosec // false positive
	pwmPinSetErrorPattern = "%s(%v) failed for id %s with %v" //nolint:gosec // false positive
)

type pwmPinSysFs struct {
	path                       string
	pin                        string
	polarityNormalIdentifier   string
	polarityInvertedIdentifier string

	sfa *sysfsFileAccess
}

func newPWMPinSysfs(sfa *sysfsFileAccess, path string, pin int, polNormIdent string, polInvIdent string) *pwmPinSysFs {
	_ = "STUB: not implemented"
	return nil
}

func (p *pwmPinSysFs) Export() error { _ = "STUB: not implemented"; return nil }

func (p *pwmPinSysFs) Unexport() error { _ = "STUB: not implemented"; return nil }

func (p *pwmPinSysFs) Enabled() (bool, error) { _ = "STUB: not implemented"; return false, nil }

func (p *pwmPinSysFs) SetEnabled(enable bool) error { _ = "STUB: not implemented"; return nil }

func (p *pwmPinSysFs) Polarity() (bool, error) { _ = "STUB: not implemented"; return false, nil }

func (p *pwmPinSysFs) SetPolarity(normal bool) error { _ = "STUB: not implemented"; return nil }

func (p *pwmPinSysFs) Period() (uint32, error) { _ = "STUB: not implemented"; return 0, nil }

//nolint:gosec // TODO: fix later

func (p *pwmPinSysFs) SetPeriod(period uint32) error { _ = "STUB: not implemented"; return nil }

func (p *pwmPinSysFs) DutyCycle() (uint32, error) { _ = "STUB: not implemented"; return 0, nil }

//nolint:gosec // TODO: fix later

func (p *pwmPinSysFs) SetDutyCycle(duty uint32) error { _ = "STUB: not implemented"; return nil }

func (p *pwmPinSysFs) pwmExportPath() string { _ = "STUB: not implemented"; return "" }

func (p *pwmPinSysFs) pwmUnexportPath() string { _ = "STUB: not implemented"; return "" }

func (p *pwmPinSysFs) pwmDutyCyclePath() string { _ = "STUB: not implemented"; return "" }

func (p *pwmPinSysFs) pwmPeriodPath() string { _ = "STUB: not implemented"; return "" }

func (p *pwmPinSysFs) pwmEnablePath() string { _ = "STUB: not implemented"; return "" }

func (p *pwmPinSysFs) pwmPolarityPath() string { _ = "STUB: not implemented"; return "" }

func (p *pwmPinSysFs) printState() { _ = "STUB: not implemented"; return }
