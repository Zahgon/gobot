package gopigo3

import (
	"math"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/spi"
)

const goPiGo3Address = 0x08

const (
	NONE byte = iota
	GET_MANUFACTURER
	GET_NAME
	GET_HARDWARE_VERSION
	GET_FIRMWARE_VERSION
	GET_ID
	SET_LED
	GET_VOLTAGE_5V
	GET_VOLTAGE_VCC
	SET_SERVO
	SET_MOTOR_PWM
	SET_MOTOR_POSITION
	SET_MOTOR_POSITION_KP
	SET_MOTOR_POSITION_KD
	SET_MOTOR_DPS
	SET_MOTOR_LIMITS
	OFFSET_MOTOR_ENCODER
	GET_MOTOR_ENCODER_LEFT
	GET_MOTOR_ENCODER_RIGHT
	GET_MOTOR_STATUS_LEFT
	GET_MOTOR_STATUS_RIGHT
	SET_GROVE_TYPE
	SET_GROVE_MODE
	SET_GROVE_STATE
	SET_GROVE_PWM_DUTY
	SET_GROVE_PWM_FREQUENCY
	GET_GROVE_VALUE_1
	GET_GROVE_VALUE_2
	GET_GROVE_STATE_1_1
	GET_GROVE_STATE_1_2
	GET_GROVE_STATE_2_1
	GET_GROVE_STATE_2_2
	GET_GROVE_VOLTAGE_1_1
	GET_GROVE_VOLTAGE_1_2
	GET_GROVE_VOLTAGE_2_1
	GET_GROVE_VOLTAGE_2_2
	GET_GROVE_ANALOG_1_1
	GET_GROVE_ANALOG_1_2
	GET_GROVE_ANALOG_2_1
	GET_GROVE_ANALOG_2_2
	START_GROVE_I2C_1
	START_GROVE_I2C_2
)

const (
	WHEEL_BASE_WIDTH = 117

	WHEEL_DIAMETER = 66.5

	WHEEL_BASE_CIRCUMFERENCE = WHEEL_BASE_WIDTH * math.Pi

	WHEEL_CIRCUMFERENCE = WHEEL_DIAMETER * math.Pi

	MOTOR_GEAR_RATIO = 120

	ENCODER_TICKS_PER_ROTATION = 6

	MOTOR_TICKS_PER_DEGREE = ((MOTOR_GEAR_RATIO * ENCODER_TICKS_PER_ROTATION) / 360.0)
	GROVE_I2C_LENGTH_LIMIT = 16
	MOTOR_FLOAT            = -128
)

type GroveMode byte

const (
	GROVE_INPUT_DIGITAL          GroveMode = 0
	GROVE_OUTPUT_DIGITAL         GroveMode = 1
	GROVE_INPUT_DIGITAL_PULLUP   GroveMode = 2
	GROVE_INPUT_DIGITAL_PULLDOWN GroveMode = 3
	GROVE_INPUT_ANALOG           GroveMode = 4
	GROVE_OUTPUT_PWM             GroveMode = 5
	GROVE_INPUT_ANALOG_PULLUP    GroveMode = 6
	GROVE_INPUT_ANALOG_PULLDOWN  GroveMode = 7
)

type Servo byte

const (
	SERVO_1 Servo = 0x01
	SERVO_2 Servo = 0x02
)

type Motor byte

const (
	MOTOR_LEFT  Motor = 0x01
	MOTOR_RIGHT Motor = 0x02
)

type Led byte

const (
	LED_EYE_RIGHT     Led = 0x01
	LED_EYE_LEFT      Led = 0x02
	LED_BLINKER_LEFT  Led = 0x04
	LED_BLINKER_RIGHT Led = 0x08
	LED_WIFI          Led = 0x80
)

type Grove byte

const (
	AD11     string = "AD_1_1"
	AD12     string = "AD_1_2"
	AD21     string = "AD_2_1"
	AD22     string = "AD_2_2"
	AD_1_1_G Grove  = 0x01
	AD_1_2_G Grove  = 0x02
	AD_2_1_G Grove  = 0x04
	AD_2_2_G Grove  = 0x08
	AD_1_G   Grove  = AD_1_1_G + AD_1_2_G
	AD_2_G   Grove  = AD_2_1_G + AD_2_2_G
)

type GroveType int

const (
	CUSTOM        GroveType = 1
	IR_DI_REMOTE  GroveType = 2
	IR_EV3_REMOTE GroveType = 3
	US            GroveType = 4
	I2C           GroveType = 5
)

type GroveState int

const (
	VALID_DATA GroveState = iota
	NOT_CONFIGURED
	CONFIGURING
	NO_DATA
	I2C_ERROR
)

type Driver struct {
	spi.Config

	name       string
	connector  spi.Connector
	connection spi.Connection
}

func NewDriver(a spi.Connector, options ...func(spi.Config)) *Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) Name() string { _ = "STUB: not implemented"; return "" }

func (d *Driver) SetName(n string) { _ = "STUB: not implemented"; return }

func (d *Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (d *Driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (d *Driver) GetManufacturerName() (string, error) { _ = "STUB: not implemented"; return "", nil }

func (d *Driver) GetBoardName() (string, error) { _ = "STUB: not implemented"; return "", nil }

func (d *Driver) GetHardwareVersion() (string, error) { _ = "STUB: not implemented"; return "", nil }

func (d *Driver) GetFirmwareVersion() (string, error) { _ = "STUB: not implemented"; return "", nil }

func (d *Driver) GetSerialNumber() (string, error) { _ = "STUB: not implemented"; return "", nil }

func (d *Driver) Get5vVoltage() (float32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *Driver) GetBatteryVoltage() (float32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *Driver) SetLED(led Led, red, green, blue uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) SetServo(srvo Servo, us uint16) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) ServoWrite(port string, angle byte) error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

func (d *Driver) SetMotorPower(motor Motor, power int8) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) SetMotorPosition(motor Motor, position int) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) SetMotorDps(motor Motor, dps int) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) SetMotorLimits(motor Motor, power int8, dps int) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:nonamedreturns // sufficient here
func (d *Driver) GetMotorStatus(motor Motor) (flags uint8, power uint16, encoder, dps int, err error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, 0, nil
}

//nolint:gosec // TODO: fix later

func (d *Driver) GetMotorEncoder(motor Motor) (int64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *Driver) OffsetMotorEncoder(motor Motor, offset float64) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) SetGroveType(port Grove, gType GroveType) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) SetGroveMode(port Grove, mode GroveMode) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) SetPWMDuty(port Grove, duty uint16) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) SetPWMFreq(port Grove, freq uint16) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) PwmWrite(pin string, val byte) error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

func (d *Driver) AnalogRead(pin string) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *Driver) DigitalWrite(pin string, val byte) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) DigitalRead(pin string) (int, error) { _ = "STUB: not implemented"; return 0, nil }

//nolint:nonamedreturns // sufficient here
func getGroveAddresses(pin string) (gPin, gPort Grove, analog, state byte, err error) {
	_ = "STUB: not implemented"
	return *new(Grove), *new(Grove), 0, 0, nil
}

func (d *Driver) responseValid(response []byte) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) valueValid(value []byte) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) readBytes(address byte, msg byte, numBytes int) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *Driver) readUint16(address, msg byte) (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *Driver) readUint32(address, msg byte) (uint32, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *Driver) writeBytes(w []byte) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) resetAll() error { _ = "STUB: not implemented"; return nil }
