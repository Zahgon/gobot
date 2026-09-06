package gpio

type RgbLedDriver struct {
	*driver

	pinRed     string
	redColor   byte
	pinGreen   string
	greenColor byte
	pinBlue    string
	blueColor  byte
	high       bool
}

func NewRgbLedDriver(a PwmWriter, redPin string, greenPin string, bluePin string, opts ...interface{}) *RgbLedDriver {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // no error return value, so there is no better way
	return nil
}

//nolint:forcetypeassert // ok here

func (d *RgbLedDriver) Pin() string { _ = "STUB: not implemented"; return "" }

func (d *RgbLedDriver) RedPin() string { _ = "STUB: not implemented"; return "" }

func (d *RgbLedDriver) GreenPin() string { _ = "STUB: not implemented"; return "" }

func (d *RgbLedDriver) BluePin() string { _ = "STUB: not implemented"; return "" }

func (d *RgbLedDriver) State() bool { _ = "STUB: not implemented"; return false }

func (d *RgbLedDriver) On() error { _ = "STUB: not implemented"; return nil }

func (d *RgbLedDriver) Off() error { _ = "STUB: not implemented"; return nil }

func (d *RgbLedDriver) Toggle() error { _ = "STUB: not implemented"; return nil }

func (d *RgbLedDriver) SetLevel(pin string, level byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *RgbLedDriver) SetRGB(r, g, b byte) error { _ = "STUB: not implemented"; return nil }
