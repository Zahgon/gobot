package system

type sysfsFileAccess struct {
	fs         filesystem
	readBufLen uint16
}

type sysfsFile struct {
	sfa       sysfsFileAccess
	file      File
	sysfsPath string
}

func (sfa sysfsFileAccess) readInteger(path string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (sfa sysfsFileAccess) read(path string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (sfa sysfsFileAccess) writeInteger(path string, val int) error {
	_ = "STUB: not implemented"
	return nil
}

func (sfa sysfsFileAccess) write(path string, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (sfa sysfsFileAccess) openRead(path string) (*sysfsFile, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (sfa sysfsFileAccess) openWrite(path string) (*sysfsFile, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (sfa sysfsFileAccess) openReadWrite(path string) (*sysfsFile, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (sf *sysfsFile) close() error { _ = "STUB: not implemented"; return nil }

func (sf *sysfsFile) readInteger() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (sf *sysfsFile) read() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (sf *sysfsFile) writeInteger(val int) error { _ = "STUB: not implemented"; return nil }

func (sf *sysfsFile) write(data []byte) error { _ = "STUB: not implemented"; return nil }
