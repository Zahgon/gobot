package i2c

const pca9501DefaultAddress = 0x3F

type PCA9501Driver struct {
	*Driver

	connectionMem Connection
}

func NewPCA9501Driver(a Connector, options ...func(Config)) *PCA9501Driver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

func (d *PCA9501Driver) WriteGPIO(pin uint8, val uint8) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

func (d *PCA9501Driver) ReadGPIO(pin uint8) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

//nolint:gosec // TODO: fix later

func (d *PCA9501Driver) ReadEEPROM(address uint8) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *PCA9501Driver) WriteEEPROM(address uint8, val uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCA9501Driver) initialize() error { _ = "STUB: not implemented"; return nil }
