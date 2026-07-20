package i2c

import (
	"github.com/sigurn/crc8"
)

const sht2xDefaultAddress = 0x40

const (
	SHT2xAccuracyLow = byte(0x01)

	SHT2xAccuracyMedium = byte(0x80)

	SHT2xAccuracyHigh = byte(0x00)

	SHT2xTriggerTempMeasureHold = 0xe3

	SHT2xTriggerHumdMeasureHold = 0xe5

	SHT2xTriggerTempMeasureNohold = 0xf3

	SHT2xTriggerHumdMeasureNohold = 0xf5

	SHT2xWriteUserReg = 0xe6

	SHT2xReadUserReg = 0xe7

	SHT2xSoftReset = 0xfe
)

type SHT2xDriver struct {
	*Driver

	Units    string
	accuracy byte
	crcTable *crc8.Table
}

func NewSHT2xDriver(c Connector, options ...func(Config)) *SHT2xDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *SHT2xDriver) Accuracy() byte { _ = "STUB: not implemented"; return 0 }

func (d *SHT2xDriver) SetAccuracy(acc byte) error { _ = "STUB: not implemented"; return nil }

func (d *SHT2xDriver) Reset() error { _ = "STUB: not implemented"; return nil }

func (d *SHT2xDriver) Temperature() (float32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *SHT2xDriver) Humidity() (float32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *SHT2xDriver) readSensor(cmd byte) (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *SHT2xDriver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *SHT2xDriver) sendAccuracy() error { _ = "STUB: not implemented"; return nil }
