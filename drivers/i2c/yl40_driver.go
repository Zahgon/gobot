package i2c

import (
	"time"

	"gobot.io/x/gobot/v2/drivers/aio"
)

const yl40DefaultAddress = 0x48

const yl40Debug = false

type YL40Pin string

const (
	YL40Bri YL40Pin = "brightness"

	YL40Temp YL40Pin = "temperature"

	YL40AIN2 YL40Pin = "analog input AIN2"

	YL40Poti YL40Pin = "potentiometer"

	YL40AOUT YL40Pin = "analog output"
)

const (
	yl40LedDefaultVal = 1.7

	yl40DefaultRefresh = 0
)

type yl40Sensor struct {
	interval time.Duration
	scaler   func(input int) (value float64)
}

type yl40Config struct {
	sensors    map[YL40Pin]*yl40Sensor
	aOutScaler func(input float64) (value int)
}

var yl40Pins = map[YL40Pin]string{
	YL40Bri:  "s.0",
	YL40Temp: "s.1",
	YL40AIN2: "s.2",
	YL40Poti: "s.3",
	YL40AOUT: "aOut.0",
}

type YL40Driver struct {
	*PCF8591Driver

	conf yl40Config

	aBri  *aio.AnalogSensorDriver
	aTemp *aio.TemperatureSensorDriver
	aAIN2 *aio.AnalogSensorDriver
	aPoti *aio.AnalogSensorDriver
	aOut  *aio.AnalogActuatorDriver
}

func NewYL40Driver(a Connector, options ...func(Config)) *YL40Driver {
	_ = "STUB: not implemented"
	return nil
}

func WithYL40Interval(pin YL40Pin, val time.Duration) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithYL40InputScaler(pin YL40Pin, scaler func(input int) (value float64)) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithYL40OutputScaler(scaler func(input float64) (value int)) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func (y *YL40Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (y *YL40Driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (y *YL40Driver) Read(pin YL40Pin) (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func (y *YL40Driver) ReadBrightness() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func (y *YL40Driver) ReadTemperature() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func (y *YL40Driver) ReadAIN2() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func (y *YL40Driver) ReadPotentiometer() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func (y *YL40Driver) Value(pin YL40Pin) (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func (y *YL40Driver) Brightness() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func (y *YL40Driver) Temperature() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func (y *YL40Driver) AIN2() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func (y *YL40Driver) Potentiometer() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func (y *YL40Driver) AOUT() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func (y *YL40Driver) Write(val float64) error { _ = "STUB: not implemented"; return nil }
