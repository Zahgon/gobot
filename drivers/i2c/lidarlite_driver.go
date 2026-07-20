package i2c

const lidarliteDefaultAddress = 0x62

type LIDARLiteDriver struct {
	*Driver
}

func NewLIDARLiteDriver(c Connector, options ...func(Config)) *LIDARLiteDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *LIDARLiteDriver) Distance() (int, error) { _ = "STUB: not implemented"; return 0, nil }
