package i2c

import (
	"errors"
	"time"

	"github.com/sigurn/crc8"
)

const SHT3xAddressA = 0x44

const SHT3xAddressB = 0x45

const SHT3xAccuracyLow = 0x16

const SHT3xAccuracyMedium = 0x0b

const SHT3xAccuracyHigh = 0x00

var (
	crc8Params = crc8.Params{
		Poly: 0x31, Init: 0xff, RefIn: false, RefOut: false, XorOut: 0x00, Check: 0xf7, Name: "CRC-8/SENSIRON",
	}
	ErrInvalidAccuracy = errors.New("invalid accuracy")
	ErrInvalidCrc      = errors.New("invalid crc")
	ErrInvalidTemp     = errors.New("invalid temperature units")
)

type SHT3xDriver struct {
	*Driver

	Units    string
	accuracy byte
	delay    time.Duration
	crcTable *crc8.Table
}

func NewSHT3xDriver(c Connector, options ...func(Config)) *SHT3xDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *SHT3xDriver) Accuracy() byte { _ = "STUB: not implemented"; return 0 }

func (d *SHT3xDriver) SetAccuracy(a byte) error { _ = "STUB: not implemented"; return nil }

func (d *SHT3xDriver) SerialNumber() (uint32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *SHT3xDriver) Heater() (bool, error) { _ = "STUB: not implemented"; return false, nil }

func (d *SHT3xDriver) SetHeater(enabled bool) error { _ = "STUB: not implemented"; return nil }

//nolint:nonamedreturns // is sufficient here
func (d *SHT3xDriver) Sample() (temp float32, rh float32, err error) {
	_ = "STUB: not implemented"
	return 0, 0, nil
}

func (d *SHT3xDriver) getStatusRegister() (uint16, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *SHT3xDriver) sendCommandDelayGetResponse(send []byte, delay *time.Duration, expect int) ([]uint16, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
