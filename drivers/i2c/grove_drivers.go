package i2c

type GroveLcdDriver struct {
	*JHD1313M1Driver
}

type GroveAccelerometerDriver struct {
	*MMA7660Driver
}

func NewGroveLcdDriver(a Connector, options ...func(Config)) *GroveLcdDriver {
	_ = "STUB: not implemented"
	return nil
}

func NewGroveAccelerometerDriver(a Connector, options ...func(Config)) *GroveAccelerometerDriver {
	_ = "STUB: not implemented"
	return nil
}
