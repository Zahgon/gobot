package i2c

import (
	"fmt"
)

const (
	pca953xDebug          = false
	pca953xDefaultAddress = 0x63
)

type pca953xRegister uint8

type PCA953xGPIOMode uint8

const (
	pca953xRegInp  pca953xRegister = 0x00
	pca953xRegPsc0 pca953xRegister = 0x01
	pca953xRegPwm0 pca953xRegister = 0x02
	pca953xRegPsc1 pca953xRegister = 0x03
	pca953xRegPwm1 pca953xRegister = 0x04
	pca953xRegLs0  pca953xRegister = 0x05
	pca953xRegLs1  pca953xRegister = 0x06

	pca953xAiMask = 0x10

	PCA953xModeHighImpedance PCA953xGPIOMode = 0x00

	PCA953xModeLowImpedance PCA953xGPIOMode = 0x01

	PCA953xModePwm0 PCA953xGPIOMode = 0x02

	PCA953xModePwm1 PCA953xGPIOMode = 0x03
)

var (
	errToSmallPeriod    = fmt.Errorf("given Period to small, must be at least 1/152s (~6.58ms) or 152Hz")
	errToBigPeriod      = fmt.Errorf("given Period to high, must be max. 256/152s (~1.68s) or 152/256Hz (~0.6Hz)")
	errToSmallDutyCycle = fmt.Errorf("given Duty Cycle to small, must be at least 0%%")
	errToBigDutyCycle   = fmt.Errorf("given Duty Cycle to high, must be max. 100%%")
)

type PCA953xDriver struct {
	*Driver
}

func NewPCA953xDriver(c Connector, options ...func(Config)) *PCA953xDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCA953xDriver) SetLED(idx uint8, mode PCA953xGPIOMode) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCA953xDriver) WriteGPIO(idx uint8, val uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCA953xDriver) ReadGPIO(idx uint8) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *PCA953xDriver) WritePeriod(idx uint8, valSec float32) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCA953xDriver) ReadPeriod(idx uint8) (float32, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *PCA953xDriver) WriteFrequency(idx uint8, valHz float32) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCA953xDriver) ReadFrequency(idx uint8) (float32, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *PCA953xDriver) WriteDutyCyclePercent(idx uint8, valPercent float32) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCA953xDriver) ReadDutyCyclePercent(idx uint8) (float32, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *PCA953xDriver) writeLED(idx uint8, mode PCA953xGPIOMode) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCA953xDriver) writeRegister(regAddress pca953xRegister, val uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCA953xDriver) readRegister(regAddress pca953xRegister) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func pca953xCalcPsc(valSec float32) (uint8, error) { _ = "STUB: not implemented"; return 0, nil }

func pca953xCalcPeriod(psc uint8) float32 { _ = "STUB: not implemented"; return 0 }

func pca953xCalcPwm(valPercent float32) (uint8, error) { _ = "STUB: not implemented"; return 0, nil }

func pca953xCalcDutyCyclePercent(pwm uint8) float32 { _ = "STUB: not implemented"; return 0 }
