package i2c

type i2cConfig struct {
	bus     int
	address int
}

func NewConfig() Config { _ = "STUB: not implemented"; return *new(Config) }

func WithBus(bus int) func(Config) { _ = "STUB: not implemented"; return nil }

func WithAddress(address int) func(Config) { _ = "STUB: not implemented"; return nil }

func (i *i2cConfig) SetBus(bus int) { _ = "STUB: not implemented"; return }

func (i *i2cConfig) GetBusOrDefault(d int) int { _ = "STUB: not implemented"; return 0 }

func (i *i2cConfig) SetAddress(address int) { _ = "STUB: not implemented"; return }

func (i *i2cConfig) GetAddressOrDefault(a int) int { _ = "STUB: not implemented"; return 0 }
