package system

type analogPinSysFs struct {
	sysfsPath string
	r, w      bool
	sfa       *sysfsFileAccess
}

func newAnalogPinSysfs(sfa *sysfsFileAccess, path string, r, w bool) *analogPinSysFs {
	_ = "STUB: not implemented"
	return nil
}

func (p *analogPinSysFs) Read() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (p *analogPinSysFs) Write(val int) error { _ = "STUB: not implemented"; return nil }
