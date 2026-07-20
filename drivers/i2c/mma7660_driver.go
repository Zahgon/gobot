package i2c

const mma7660DefaultAddress = 0x4c

const (
	MMA7660_X              = 0x00
	MMA7660_Y              = 0x01
	MMA7660_Z              = 0x02
	MMA7660_TILT           = 0x03
	MMA7660_SRST           = 0x04
	MMA7660_SPCNT          = 0x05
	MMA7660_INTSU          = 0x06
	MMA7660_MODE           = 0x07
	MMA7660_STAND_BY       = 0x00
	MMA7660_ACTIVE         = 0x01
	MMA7660_SR             = 0x08
	MMA7660_AUTO_SLEEP_120 = 0x00
	MMA7660_AUTO_SLEEP_64  = 0x01
	MMA7660_AUTO_SLEEP_32  = 0x02
	MMA7660_AUTO_SLEEP_16  = 0x03
	MMA7660_AUTO_SLEEP_8   = 0x04
	MMA7660_AUTO_SLEEP_4   = 0x05
	MMA7660_AUTO_SLEEP_2   = 0x06
	MMA7660_AUTO_SLEEP_1   = 0x07
	MMA7660_PDET           = 0x09
	MMA7660_PD             = 0x0A
)

type MMA7660Driver struct {
	*Driver
}

func NewMMA7660Driver(c Connector, options ...func(Config)) *MMA7660Driver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:nonamedreturns // is sufficient here
func (d *MMA7660Driver) Acceleration(x, y, z float64) (ax, ay, az float64) {
	_ = "STUB: not implemented"
	return 0, 0, 0
}

//nolint:nonamedreturns // is sufficient here
func (d *MMA7660Driver) XYZ() (x float64, y float64, z float64, err error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, nil
}

func (d *MMA7660Driver) initialize() error { _ = "STUB: not implemented"; return nil }
