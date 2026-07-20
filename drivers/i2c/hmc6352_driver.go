package i2c

const hmc6352DefaultAddress = 0x21

type HMC6352Driver struct {
	*Driver
}

func NewHMC6352Driver(c Connector, options ...func(Config)) *HMC6352Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *HMC6352Driver) Heading() (uint16, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *HMC6352Driver) initialize() error { _ = "STUB: not implemented"; return nil }
