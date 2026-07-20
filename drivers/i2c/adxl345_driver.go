package i2c

const adxl345Debug = false

const (
	ADXL345AddressPullUp  = 0x1D
	adxl345DefaultAddress = 0x53
)

type (
	ADXL345RateConfig    uint8
	ADXL345FsRangeConfig uint8
)

const (
	adxl345Reg_DEVID          = 0x00
	adxl345Reg_THRESH_TAP     = 0x1D
	adxl345Reg_OFSX           = 0x1E
	adxl345Reg_OFSY           = 0x1F
	adxl345Reg_OFSZ           = 0x20
	adxl345Reg_DUR            = 0x21
	adxl345Reg_LATENT         = 0x22
	adxl345Reg_WINDOW         = 0x23
	adxl345Reg_THRESH_ACT     = 0x24
	adxl345Reg_THRESH_INACT   = 0x25
	adxl345Reg_TIME_INACT     = 0x26
	adxl345Reg_ACT_INACT_CTL  = 0x27
	adxl345Reg_THRESH_FF      = 0x28
	adxl345Reg_TIME_FF        = 0x29
	adxl345Reg_TAP_AXES       = 0x2A
	adxl345Reg_ACT_TAP_STATUS = 0x2B
	adxl345Reg_BW_RATE        = 0x2C
	adxl345Reg_POWER_CTL      = 0x2D
	adxl345Reg_INT_ENABLE     = 0x2E
	adxl345Reg_INT_MAP        = 0x2F
	adxl345Reg_INT_SOUCE      = 0x30
	adxl345Reg_DATA_FORMAT    = 0x31
	adxl345Reg_DATAX0         = 0x32
	adxl345Reg_DATAX1         = 0x33
	adxl345Reg_DATAY0         = 0x34
	adxl345Reg_DATAY1         = 0x35
	adxl345Reg_DATAZ0         = 0x36
	adxl345Reg_DATAZ1         = 0x37
	adxl345Reg_FIFO_CTL       = 0x38
	adxl345Reg_FIFO_STATUS    = 0x39

	adxl345Rate_LowPowerBit = 0x10

	ADXL345Rate_100mHZ   ADXL345RateConfig = 0x00
	ADXL345Rate_200mHZ   ADXL345RateConfig = 0x01
	ADXL345Rate_390mHZ   ADXL345RateConfig = 0x02
	ADXL345Rate_780mHZ   ADXL345RateConfig = 0x03
	ADXL345Rate_1560mHZ  ADXL345RateConfig = 0x04
	ADXL345Rate_3130mHZ  ADXL345RateConfig = 0x05
	ADXL345Rate_6250mHZ  ADXL345RateConfig = 0x06
	ADXL345Rate_12500mHZ ADXL345RateConfig = 0x07
	ADXL345Rate_25HZ     ADXL345RateConfig = 0x08
	ADXL345Rate_50HZ     ADXL345RateConfig = 0x09
	ADXL345Rate_100HZ    ADXL345RateConfig = 0x0A
	ADXL345Rate_200HZ    ADXL345RateConfig = 0x0B
	ADXL345Rate_400HZ    ADXL345RateConfig = 0x0C
	ADXL345Rate_800HZ    ADXL345RateConfig = 0x0D
	ADXL345Rate_1600HZ   ADXL345RateConfig = 0x0E
	ADXL345Rate_3200HZ   ADXL345RateConfig = 0x0F

	ADXL345FsRange_2G  ADXL345FsRangeConfig = 0x00
	ADXL345FsRange_4G  ADXL345FsRangeConfig = 0x01
	ADXL345FsRange_8G  ADXL345FsRangeConfig = 0x02
	ADXL345FsRange_16G ADXL345FsRangeConfig = 0x03
)

type ADXL345Driver struct {
	*Driver

	powerCtl   adxl345PowerCtl
	dataFormat adxl345DataFormat
	bwRate     adxl345BwRate
}

type adxl345PowerCtl struct {
	link      uint8
	autoSleep uint8
	measure   uint8
	sleep     uint8
	wakeUp    uint8
}

type adxl345DataFormat struct {
	selfTest       uint8
	spi            uint8
	intInvert      uint8
	fullRes        uint8
	justify        uint8
	fullScaleRange ADXL345FsRangeConfig
}

type adxl345BwRate struct {
	lowPower bool
	rate     ADXL345RateConfig
}

func NewADXL345Driver(c Connector, options ...func(Config)) *ADXL345Driver {
	_ = "STUB: not implemented"
	return nil
}

func WithADXL345LowPowerMode(val bool) func(Config) { _ = "STUB: not implemented"; return nil }

func WithADXL345DataOutputRate(val ADXL345RateConfig) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithADXL345FullScaleRange(val ADXL345FsRangeConfig) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func (d *ADXL345Driver) UseLowPower(lowPower bool) error { _ = "STUB: not implemented"; return nil }

func (d *ADXL345Driver) SetRate(rate ADXL345RateConfig) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *ADXL345Driver) SetRange(fullScaleRange ADXL345FsRangeConfig) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *ADXL345Driver) XYZ() (float64, float64, float64, error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, nil
}

func (d *ADXL345Driver) RawXYZ() (int16, int16, int16, error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, nil
}

func (d *ADXL345Driver) readRawData() (int16, int16, int16, error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, nil
}

//nolint:gosec // TODO: fix later
//nolint:gosec // TODO: fix later
//nolint:gosec // TODO: fix later

func (d *ADXL345Driver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *ADXL345Driver) shutdown() error { _ = "STUB: not implemented"; return nil }

func (d *adxl345DataFormat) convertToG(rawValue int16) float64 { _ = "STUB: not implemented"; return 0 }

func (p *adxl345PowerCtl) toByte() uint8 { _ = "STUB: not implemented"; return 0 }

func (d *adxl345DataFormat) toByte() uint8 { _ = "STUB: not implemented"; return 0 }

func (b *adxl345BwRate) toByte() uint8 { _ = "STUB: not implemented"; return 0 }
