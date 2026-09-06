package gpio

type ServoDriver struct {
	*driver

	currentAngle byte
}

func NewServoDriver(a ServoWriter, pin string, opts ...interface{}) *ServoDriver {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // no error return value, so there is no better way
	return nil
}

//nolint:forcetypeassert // ok here

func (d *ServoDriver) Move(angle uint8) error { _ = "STUB: not implemented"; return nil }

func (d *ServoDriver) ToMin() error { _ = "STUB: not implemented"; return nil }

func (d *ServoDriver) ToCenter() error { _ = "STUB: not implemented"; return nil }

func (d *ServoDriver) ToMax() error { _ = "STUB: not implemented"; return nil }

func (d *ServoDriver) Angle() uint8 { _ = "STUB: not implemented"; return 0 }
