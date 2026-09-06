package i2c

const bh1750DefaultAddress = 0x23

const (
	BH1750_POWER_DOWN                 = 0x00
	BH1750_POWER_ON                   = 0x01
	BH1750_RESET                      = 0x07
	BH1750_CONTINUOUS_HIGH_RES_MODE   = 0x10
	BH1750_CONTINUOUS_HIGH_RES_MODE_2 = 0x11
	BH1750_CONTINUOUS_LOW_RES_MODE    = 0x13
	BH1750_ONE_TIME_HIGH_RES_MODE     = 0x20
	BH1750_ONE_TIME_HIGH_RES_MODE_2   = 0x21
	BH1750_ONE_TIME_LOW_RES_MODE      = 0x23
)

type BH1750Driver struct {
	*Driver

	mode byte
}

func NewBH1750Driver(c Connector, options ...func(Config)) *BH1750Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *BH1750Driver) RawSensorData() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *BH1750Driver) Lux() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *BH1750Driver) initialize() error { _ = "STUB: not implemented"; return nil }
