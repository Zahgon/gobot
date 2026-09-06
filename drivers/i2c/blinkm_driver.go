package i2c

const blinkmDefaultAddress = 0x09

type BlinkMDriver struct {
	*Driver
}

func NewBlinkMDriver(c Connector, options ...func(Config)) *BlinkMDriver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

func (b *BlinkMDriver) Rgb(red byte, green byte, blue byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (b *BlinkMDriver) Fade(red byte, green byte, blue byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (b *BlinkMDriver) FirmwareVersion() (string, error) { _ = "STUB: not implemented"; return "", nil }

func (b *BlinkMDriver) Color() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (b *BlinkMDriver) initialize() error { _ = "STUB: not implemented"; return nil }
