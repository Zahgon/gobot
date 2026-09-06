//nolint:lll // ok here
package i2c

const (
	l3gd20hDebug          = false
	l3gd20hDefaultAddress = 0x6B
)

const (
	l3gd20hReg_Ctl1    = 0x20
	l3gd20hReg_Ctl4    = 0x23
	l3gd20hReg_OutXLSB = 0x28

	l3gd20hCtl1_NormalModeBit = 0x08
	l3gd20hCtl1_EnableZBit    = 0x04
	l3gd20hCtl1_EnableYBit    = 0x02
	l3gd20hCtl1_EnableXBit    = 0x01

	l3gd20hCtl4_FullScaleRangeBits = 0x30
)

type L3GD20HScale byte

const (
	L3GD20HScale250dps L3GD20HScale = 0x00

	L3GD20HScale500dps L3GD20HScale = 0x10

	L3GD20HScale2001dps L3GD20HScale = 0x20

	L3GD20HScale2000dps L3GD20HScale = 0x30
)

var l3gdhSensibility = map[L3GD20HScale]float32{
	L3GD20HScale250dps:  0.00875,
	L3GD20HScale500dps:  0.0175,
	L3GD20HScale2001dps: 0.07,
	L3GD20HScale2000dps: 0.07,
}

type L3GD20HDriver struct {
	*Driver

	scale L3GD20HScale
}

func NewL3GD20HDriver(c Connector, options ...func(Config)) *L3GD20HDriver {
	_ = "STUB: not implemented"
	return nil
}

func WithL3GD20HFullScaleRange(val L3GD20HScale) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func (d *L3GD20HDriver) SetScale(s L3GD20HScale) { _ = "STUB: not implemented"; return }

func (d *L3GD20HDriver) Scale() L3GD20HScale { _ = "STUB: not implemented"; return *new(L3GD20HScale) }

func (d *L3GD20HDriver) FullScaleRange() (uint8, error) { _ = "STUB: not implemented"; return 0, nil }

//nolint:nonamedreturns // is sufficient here
func (d *L3GD20HDriver) XYZ() (x float32, y float32, z float32, err error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, nil
}

func (d *L3GD20HDriver) initialize() error { _ = "STUB: not implemented"; return nil }
