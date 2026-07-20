package i2c

const pca9685DefaultAddress = 0x40

const (
	pca9685Mode1Reg      = 0x00
	pca9685Mode2Reg      = 0x01
	pca9685Subadr1Reg    = 0x02
	pca9685Subadr2Reg    = 0x03
	pca9685Subadr3Reg    = 0x04
	pca9685Led0OnLReg    = 0x06
	pca9685Led0OnHReg    = 0x07
	pca9685Led0OffLReg   = 0x08
	pca9685Led0OffHReg   = 0x09
	pca9685AllLedOnLReg  = 0xFA
	pca9685AllLedOnHReg  = 0xFB
	pca9685AllLedOffLReg = 0xFC
	pca9685AllLedOffHReg = 0xFD
	pca9685PrescaleReg   = 0xFE

	pca9685Mode1RegRestartBit    = 0x80
	pca9685Mode1RegSleepBit      = 0x10
	pca9685Mode1RegAllCallBit    = 0x01
	pca9685Mode2RegInvertBit     = 0x10
	pca9685Mode2RegOutdrvBit     = 0x04
	pca9685AllLedOffHRegShutDown = 0x10
)

type PCA9685Driver struct {
	*Driver
}

func NewPCA9685Driver(c Connector, options ...func(Config)) *PCA9685Driver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:gosec // TODO: fix later

//nolint:forcetypeassert // ok here

func (d *PCA9685Driver) SetPWM(channel int, on uint16, off uint16) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCA9685Driver) SetAllPWM(on uint16, off uint16) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCA9685Driver) SetPWMFreq(freq float32) error { _ = "STUB: not implemented"; return nil }

func (d *PCA9685Driver) PwmWrite(pin string, val byte) error { _ = "STUB: not implemented"; return nil }

func (d *PCA9685Driver) ServoWrite(pin string, val byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCA9685Driver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *PCA9685Driver) shutdown() error { _ = "STUB: not implemented"; return nil }
