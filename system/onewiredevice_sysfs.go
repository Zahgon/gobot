package system

type onewireDeviceSysfs struct {
	id        string
	sysfsPath string
	sfa       *sysfsFileAccess
}

func newOneWireDeviceSysfs(sfa *sysfsFileAccess, id string) *onewireDeviceSysfs {
	_ = "STUB: not implemented"
	return nil
}

func (o *onewireDeviceSysfs) ID() string { _ = "STUB: not implemented"; return "" }

func (o *onewireDeviceSysfs) ReadData(command string, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (o *onewireDeviceSysfs) WriteData(command string, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (o *onewireDeviceSysfs) ReadInteger(command string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (o *onewireDeviceSysfs) WriteInteger(command string, val int) error {
	_ = "STUB: not implemented"
	return nil
}

func (o *onewireDeviceSysfs) Close() error { _ = "STUB: not implemented"; return nil }
