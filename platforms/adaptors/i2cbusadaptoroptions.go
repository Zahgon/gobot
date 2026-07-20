package adaptors

type I2CBusOptionApplier interface {
	apply(cfg *i2cBusConfiguration)
}

type i2cBusDebugOption bool

func (o i2cBusDebugOption) String() string { _ = "STUB: not implemented"; return "" }

func (o i2cBusDebugOption) apply(cfg *i2cBusConfiguration) { _ = "STUB: not implemented"; return }
