package i2c

const grovePiDefaultAddress = 0x04

const (
	commandReadDigital         = 1
	commandWriteDigital        = 2
	commandReadAnalog          = 3
	commandWriteAnalog         = 4
	commandSetPinMode          = 5
	commandReadUltrasonic      = 7
	commandReadFirmwareVersion = 8
	commandReadDHT             = 40
)

type GrovePiDriver struct {
	*Driver

	pins map[int]string
}

func NewGrovePiDriver(c Connector, options ...func(Config)) *GrovePiDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *GrovePiDriver) Connect() error { _ = "STUB: not implemented"; return nil }

func (d *GrovePiDriver) Finalize() error { _ = "STUB: not implemented"; return nil }

func (d *GrovePiDriver) AnalogRead(pin string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *GrovePiDriver) DigitalRead(pin string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *GrovePiDriver) UltrasonicRead(pin string, duration int) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *GrovePiDriver) FirmwareVersionRead() (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

//nolint:nonamedreturns // is sufficient here
func (d *GrovePiDriver) DHTRead(pin string, sensorType byte, duration int) (temp float32, hum float32, err error) {
	_ = "STUB: not implemented"
	return 0, 0, nil
}

func (d *GrovePiDriver) DigitalWrite(pin string, val byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *GrovePiDriver) AnalogWrite(pin string, val int) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *GrovePiDriver) SetPinMode(pin byte, mode string) error {
	_ = "STUB: not implemented"
	return nil
}

func getPin(pin string) string { _ = "STUB: not implemented"; return "" }

func (d *GrovePiDriver) setPinMode(pin byte, mode string) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *GrovePiDriver) ensurePinMode(pinNum int, mode string) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *GrovePiDriver) preparePin(pin string, mode string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *GrovePiDriver) readForCommand(command byte, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func float32Of4BytesLittleEndian(bytes []byte) float32 { _ = "STUB: not implemented"; return 0 }
