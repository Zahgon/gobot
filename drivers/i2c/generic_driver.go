package i2c

type GenericDriver struct {
	*Driver
}

func NewGenericDriver(c Connector, name string, address int, options ...func(Config)) *GenericDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *GenericDriver) WriteByte(val byte) error { _ = "STUB: not implemented"; return nil }

func (d *GenericDriver) WriteByteData(reg uint8, val byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *GenericDriver) WriteWordData(reg uint8, val uint16) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *GenericDriver) WriteBlockData(reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *GenericDriver) WriteData(reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *GenericDriver) Write(data []byte) error { _ = "STUB: not implemented"; return nil }

func (d *GenericDriver) ReadByte() (byte, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *GenericDriver) ReadByteData(reg uint8) (byte, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *GenericDriver) ReadWordData(reg uint8) (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *GenericDriver) ReadBlockData(reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *GenericDriver) ReadData(reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *GenericDriver) Read(data []byte) error { _ = "STUB: not implemented"; return nil }

func (d *GenericDriver) writeAndCheckCount(data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *GenericDriver) readAndCheckCount(data []byte) error { _ = "STUB: not implemented"; return nil }
