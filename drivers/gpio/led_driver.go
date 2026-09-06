package gpio

type LedDriver struct {
	*driver

	high bool
}

func NewLedDriver(a DigitalWriter, pin string, opts ...interface{}) *LedDriver {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // no error return value, so there is no better way
	return nil
}

//nolint:forcetypeassert // ok here

func (d *LedDriver) State() bool { _ = "STUB: not implemented"; return false }

func (d *LedDriver) On() error { _ = "STUB: not implemented"; return nil }

func (d *LedDriver) Off() error { _ = "STUB: not implemented"; return nil }

func (d *LedDriver) Toggle() error { _ = "STUB: not implemented"; return nil }

func (d *LedDriver) Brightness(level byte) error { _ = "STUB: not implemented"; return nil }
