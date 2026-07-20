package i2c

type Adafruit2327Driver struct {
	*PCA9685Driver
}

func NewAdafruit2327Driver(c Connector, options ...func(Config)) *Adafruit2327Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *Adafruit2327Driver) SetServoMotorFreq(freq float64) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Adafruit2327Driver) SetServoMotorPulse(channel byte, on, off int32) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // TODO: fix later
