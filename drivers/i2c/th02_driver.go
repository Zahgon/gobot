package i2c

import (
	"time"
)

const (
	th02Debug          = false
	th02DefaultAddress = 0x40
)

const (
	th02Reg_Status  = 0x00
	th02Reg_DataMSB = 0x01
	th02Reg_DataLSB = 0x02
	th02Reg_Config  = 0x03
	th02Reg_ID      = 0x11

	th02Config_StartBit = 0x01
	th02Config_HeatBit  = 0x02
	th02Config_TempBit  = 0x10
	th02Config_FastBit  = 0x20
)

const (
	TH02HighAccuracy = 0
	TH02LowAccuracy  = 1
)

type TH02Driver struct {
	*Driver

	Units    string
	heating  bool
	fastMode bool
}

func NewTH02Driver(a Connector, options ...func(Config)) *TH02Driver {
	_ = "STUB: not implemented"
	return nil
}

func WithTH02FastMode(val int) func(Config) { _ = "STUB: not implemented"; return nil }

func (d *TH02Driver) Accuracy() byte { _ = "STUB: not implemented"; return 0 }

func (d *TH02Driver) SetAccuracy(a byte) { _ = "STUB: not implemented"; return }

func (d *TH02Driver) SerialNumber() (uint8, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *TH02Driver) FastMode() (bool, error) { _ = "STUB: not implemented"; return false, nil }

func (d *TH02Driver) SetHeater(state bool) error { _ = "STUB: not implemented"; return nil }

func (d *TH02Driver) Heater() (bool, error) { _ = "STUB: not implemented"; return false, nil }

//nolint:nonamedreturns // is sufficient here
func (d *TH02Driver) Sample() (temperature float32, relhumidity float32, _ error) {
	_ = "STUB: not implemented"
	return 0, 0, nil
}

func (d *TH02Driver) createConfig(measurement bool, readTemp bool) byte {
	_ = "STUB: not implemented"
	return 0
}

func (d *TH02Driver) waitAndReadData() (uint16, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *TH02Driver) waitForReady(dur *time.Duration) error { _ = "STUB: not implemented"; return nil }
