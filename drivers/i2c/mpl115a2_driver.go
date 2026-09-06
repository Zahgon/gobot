package i2c

import (
	"gobot.io/x/gobot/v2"
)

const mpl115a2DefaultAddress = 0x60

const (
	mpl115A2Reg_PressureMSB = 0x00
	mpl115A2Reg_PressureLSB = 0x01
	mpl115A2Reg_TempMSB     = 0x02
	mpl115A2Reg_TempLSB     = 0x03

	mpl115A2Reg_A0_MSB  = 0x04
	mpl115A2Reg_A0_LSB  = 0x05
	mpl115A2Reg_B1_MSB  = 0x06
	mpl115A2Reg_B1_LSB  = 0x07
	mpl115A2Reg_B2_MSB  = 0x08
	mpl115A2Reg_B2_LSB  = 0x09
	mpl115A2Reg_C12_MSB = 0x0A
	mpl115A2Reg_C12_LSB = 0x0B

	mpl115A2Reg_StartConversion = 0x12
)

type MPL115A2Driver struct {
	*Driver
	gobot.Eventer

	a0  float32
	b1  float32
	b2  float32
	c12 float32
}

func NewMPL115A2Driver(c Connector, options ...func(Config)) *MPL115A2Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MPL115A2Driver) Pressure() (float32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *MPL115A2Driver) Temperature() (float32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *MPL115A2Driver) initialization() error { _ = "STUB: not implemented"; return nil }

//nolint:nonamedreturns // is sufficient here
func (d *MPL115A2Driver) getData() (p, t float32, err error) {
	_ = "STUB: not implemented"
	return 0, 0, nil
}
