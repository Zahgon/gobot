package i2c

const bme280Debug = true

type BME280HumidityOversampling uint8

const (
	bme280RegCalibDigH1      = 0xA1
	bme280RegCalibDigH2LSB   = 0xE1
	bme280RegControlHumidity = 0xF2
	bme280RegHumidityMSB     = 0xFD

	BME280CtrlHumidityNoMeasurement  BME280HumidityOversampling = 0x00
	BME280CtrlHumidityOversampling1  BME280HumidityOversampling = 0x01
	BME280CtrlHumidityOversampling2  BME280HumidityOversampling = 0x02
	BME280CtrlHumidityOversampling4  BME280HumidityOversampling = 0x03
	BME280CtrlHumidityOversampling8  BME280HumidityOversampling = 0x04
	BME280CtrlHumidityOversampling16 BME280HumidityOversampling = 0x05
)

type bmeHumidityCalibrationCoefficients struct {
	h1 uint8
	h2 int16
	h3 uint8
	h4 int16
	h5 int16
	h6 int8
}

type BME280Driver struct {
	*BMP280Driver

	humCalCoeffs    *bmeHumidityCalibrationCoefficients
	ctrlHumOversamp BME280HumidityOversampling
}

func NewBME280Driver(c Connector, options ...func(Config)) *BME280Driver {
	_ = "STUB: not implemented"
	return nil
}

func WithBME280PressureOversampling(val BMP280PressureOversampling) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithBME280TemperatureOversampling(val BMP280TemperatureOversampling) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithBME280IIRFilter(val BMP280IIRFilter) func(Config) { _ = "STUB: not implemented"; return nil }

func WithBME280HumidityOversampling(val BME280HumidityOversampling) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func (d *BME280Driver) Humidity() (float32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *BME280Driver) initializationBME280() error { _ = "STUB: not implemented"; return nil }

func (d *BME280Driver) initHumidity() error { _ = "STUB: not implemented"; return nil }

func (d *BME280Driver) rawHumidity() (uint32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *BME280Driver) calculateHumidity(rawH uint32) float32 { _ = "STUB: not implemented"; return 0 }
