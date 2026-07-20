package i2c

import (
	"time"
)

const bmp180Debug = false

const bmp180DefaultAddress = 0x77

const (
	bmp180RegisterAC1MSB  = 0xAA
	bmp180RegisterCtl     = 0xF4
	bmp180RegisterDataMSB = 0xF6

	bmp180CtlTemp     = 0x2E
	bmp180CtlPressure = 0x34
)

const (
	BMP180UltraLowPower BMP180OversamplingMode = iota

	BMP180Standard

	BMP180HighResolution

	BMP180UltraHighResolution
)

type BMP180OversamplingMode uint

type bmp180CalibrationCoefficients struct {
	ac1 int16
	ac2 int16
	ac3 int16
	ac4 uint16
	ac5 uint16
	ac6 uint16
	b1  int16
	b2  int16
	mb  int16
	mc  int16
	md  int16
}

type BMP180Driver struct {
	*Driver

	oversampling BMP180OversamplingMode
	calCoeffs    *bmp180CalibrationCoefficients
}

func NewBMP180Driver(c Connector, options ...func(Config)) *BMP180Driver {
	_ = "STUB: not implemented"
	return nil
}

func WithBMP180OversamplingMode(val BMP180OversamplingMode) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func (d *BMP180Driver) Temperature() (float32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *BMP180Driver) Pressure() (float32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *BMP180Driver) initialization() error { _ = "STUB: not implemented"; return nil }

func (d *BMP180Driver) rawTemp() (int16, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *BMP180Driver) calculateTemp(rawTemp int16) float32 { _ = "STUB: not implemented"; return 0 }

func (d *BMP180Driver) calculateB5(rawTemp int16) int32 { _ = "STUB: not implemented"; return 0 }

func (d *BMP180Driver) rawPressure(oversampling BMP180OversamplingMode) (int32, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *BMP180Driver) calculatePressure(
	rawTemp int16,
	rawPressure int32,
	oversampling BMP180OversamplingMode,
) float32 {
	_ = "STUB: not implemented"
	return 0
}

//nolint:gosec // TODO: fix later
//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

func bmp180PauseForReading(oversampling BMP180OversamplingMode) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}
