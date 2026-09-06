package i2c

const bmp280Debug = true

const bmp280DefaultAddress = 0x77

type (
	BMP280PressureOversampling    uint8
	BMP280TemperatureOversampling uint8
	BMP280IIRFilter               uint8
)

const (
	bmp280RegCalib00      = 0x88
	bmp280RegCtrl         = 0xF4
	bmp280RegConf         = 0xF5
	bmp280RegPressureData = 0xF7
	bmp280RegTempData     = 0xFA

	bmp280CtrlPwrSleepMode   = 0x00
	bmp280CtrlPwrForcedMode  = 0x01
	bmp280CtrlPwrForcedMode2 = 0x02
	bmp280CtrlPwrNormalMode  = 0x03

	BMP280CtrlPressNoMeasurement  BMP280PressureOversampling = 0x00
	BMP280CtrlPressOversampling1  BMP280PressureOversampling = 0x01
	BMP280CtrlPressOversampling2  BMP280PressureOversampling = 0x02
	BMP280CtrlPressOversampling4  BMP280PressureOversampling = 0x03
	BMP280CtrlPressOversampling8  BMP280PressureOversampling = 0x04
	BMP280CtrlPressOversampling16 BMP280PressureOversampling = 0x05

	BMP280CtrlTempNoMeasurement  BMP280TemperatureOversampling = 0x00
	BMP280CtrlTempOversampling1  BMP280TemperatureOversampling = 0x01
	BMP280CtrlTempOversampling2  BMP280TemperatureOversampling = 0x02
	BMP280CtrlTempOversampling4  BMP280TemperatureOversampling = 0x03
	BMP280CtrlTempOversampling8  BMP280TemperatureOversampling = 0x04
	BMP280CtrlTempOversampling16 BMP280TemperatureOversampling = 0x05

	bmp280ConfSPIBit = 0x01

	bmp280ConfStandBy0005 = 0x00
	bmp280ConfStandBy0625 = 0x01
	bmp280ConfStandBy0125 = 0x02
	bmp280ConfStandBy0250 = 0x03
	bmp280ConfStandBy0500 = 0x04
	bmp280ConfStandBy1000 = 0x05
	bmp280ConfStandBy2000 = 0x06
	bmp280ConfStandBy4000 = 0x07

	BMP280ConfFilterOff BMP280IIRFilter = 0x00
	BMP280ConfFilter2   BMP280IIRFilter = 0x01
	BMP280ConfFilter4   BMP280IIRFilter = 0x02
	BMP280ConfFilter8   BMP280IIRFilter = 0x03
	BMP280ConfFilter16  BMP280IIRFilter = 0x04

	bmp280SeaLevelPressure = 1013.25
)

type bmp280CalibrationCoefficients struct {
	t1 uint16
	t2 int16
	t3 int16
	p1 uint16
	p2 int16
	p3 int16
	p4 int16
	p5 int16
	p6 int16
	p7 int16
	p8 int16
	p9 int16
}

type BMP280Driver struct {
	*Driver

	calCoeffs         *bmp280CalibrationCoefficients
	ctrlPwrMode       uint8
	ctrlPressOversamp BMP280PressureOversampling
	ctrlTempOversamp  BMP280TemperatureOversampling
	confFilter        BMP280IIRFilter
}

func NewBMP280Driver(c Connector, options ...func(Config)) *BMP280Driver {
	_ = "STUB: not implemented"
	return nil
}

func WithBMP280PressureOversampling(val BMP280PressureOversampling) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithBMP280TemperatureOversampling(val BMP280TemperatureOversampling) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithBMP280IIRFilter(val BMP280IIRFilter) func(Config) { _ = "STUB: not implemented"; return nil }

func (d *BMP280Driver) Temperature() (float32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *BMP280Driver) Pressure() (float32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *BMP280Driver) Altitude() (float32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *BMP280Driver) initialization() error { _ = "STUB: not implemented"; return nil }

func (d *BMP280Driver) rawTemp() (int32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *BMP280Driver) rawPressure() (int32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *BMP280Driver) calculateTemp(rawTemp int32) (float32, int32) {
	_ = "STUB: not implemented"
	return 0, 0
}

func (d *BMP280Driver) calculatePress(rawPress int32, tFine int32) float32 {
	_ = "STUB: not implemented"
	return 0
}
