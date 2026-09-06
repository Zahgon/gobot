package i2c

const bmp388Debug = false

const bmp388DefaultAddress = 0x77

type (
	BMP388Accuracy  uint8
	BMP388IIRFilter uint8
)

const (
	bmp388ChipID = 0x50

	bmp388RegChipID       = 0x00
	bmp388RegStatus       = 0x03
	bmp388RegPressureData = 0x04
	bmp388RegTempData     = 0x07
	bmp388RegPWRCTRL      = 0x1B
	bmp388RegOSR          = 0x1C
	bmp388RegODR          = 0x1D
	bmp388RegConf         = 0x1F
	bmp388RegCalib00      = 0x31
	bmp388RegCMD          = 0x7E

	bmp388PWRCTRLPressEnableBit = 0x01
	bmp388PWRCTRLTempEnableBit  = 0x02

	bmp388PWRCTRLSleep  = 0x00
	bmp388PWRCTRLForced = 0x01
	bmp388PWRCTRLNormal = 0x03

	bmp388ConfFilterCoef0   BMP388IIRFilter = 0
	bmp388ConfFilterCoef1   BMP388IIRFilter = 1
	bmp388ConfFilterCoef3   BMP388IIRFilter = 2
	bmp388ConfFilterCoef7   BMP388IIRFilter = 3
	bmp388ConfFilterCoef15  BMP388IIRFilter = 4
	bmp388ConfFilterCoef31  BMP388IIRFilter = 5
	bmp388ConfFilterCoef63  BMP388IIRFilter = 6
	bmp388ConfFilterCoef127 BMP388IIRFilter = 7

	BMP388AccuracyUltraLow  BMP388Accuracy = 0
	BMP388AccuracyLow       BMP388Accuracy = 1
	BMP388AccuracyStandard  BMP388Accuracy = 2
	BMP388AccuracyHigh      BMP388Accuracy = 3
	BMP388AccuracyUltraHigh BMP388Accuracy = 4
	BMP388AccuracyHighest   BMP388Accuracy = 5

	bmp388CMDReserved        = 0x00
	bmp388CMDExtModeEnMiddle = 0x34
	bmp388CMDFifoFlush       = 0xB0
	bmp388CMDSoftReset       = 0xB6

	bmp388SeaLevelPressure = 1013.25
)

type bmp388CalibrationCoefficients struct {
	t1  float32
	t2  float32
	t3  float32
	p1  float32
	p2  float32
	p3  float32
	p4  float32
	p5  float32
	p6  float32
	p7  float32
	p8  float32
	p9  float32
	p10 float32
	p11 float32
}

type BMP388Driver struct {
	*Driver

	calCoeffs   *bmp388CalibrationCoefficients
	ctrlPwrMode uint8
	confFilter  BMP388IIRFilter
}

func NewBMP388Driver(c Connector, options ...func(Config)) *BMP388Driver {
	_ = "STUB: not implemented"
	return nil
}

func WithBMP388IIRFilter(val BMP388IIRFilter) func(Config) { _ = "STUB: not implemented"; return nil }

func (d *BMP388Driver) Temperature(accuracy BMP388Accuracy) (float32, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *BMP388Driver) Pressure(accuracy BMP388Accuracy) (float32, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *BMP388Driver) Altitude(accuracy BMP388Accuracy) (float32, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *BMP388Driver) initialization() error { _ = "STUB: not implemented"; return nil }

func (d *BMP388Driver) rawTemp() (int32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *BMP388Driver) rawPressure() (int32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *BMP388Driver) calculateTemp(rawTemp int32) float32 { _ = "STUB: not implemented"; return 0 }

func (d *BMP388Driver) calculatePress(rawPress int32, tLin float64) float32 {
	_ = "STUB: not implemented"
	return 0
}
