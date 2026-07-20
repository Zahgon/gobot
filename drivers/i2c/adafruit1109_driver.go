package i2c

import (
	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/gpio"
)

const adafruit1109Debug = false

type adafruit1109PortPin struct {
	port string
	pin  uint8
}

type Adafruit1109Driver struct {
	*MCP23017Driver
	*gpio.HD44780Driver

	name       string
	redPin     adafruit1109PortPin
	greenPin   adafruit1109PortPin
	bluePin    adafruit1109PortPin
	selectPin  adafruit1109PortPin
	upPin      adafruit1109PortPin
	downPin    adafruit1109PortPin
	leftPin    adafruit1109PortPin
	rightPin   adafruit1109PortPin
	rwPin      adafruit1109PortPin
	rsPin      adafruit1109PortPin
	enPin      adafruit1109PortPin
	dataPinD4  adafruit1109PortPin
	dataPinD5  adafruit1109PortPin
	dataPinD6  adafruit1109PortPin
	dataPinD7  adafruit1109PortPin
	mcpStarted bool
}

func NewAdafruit1109Driver(a Connector, options ...func(Config)) *Adafruit1109Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *Adafruit1109Driver) Connect() error { _ = "STUB: not implemented"; return nil }

func (d *Adafruit1109Driver) Finalize() error { _ = "STUB: not implemented"; return nil }

func (d *Adafruit1109Driver) Name() string { _ = "STUB: not implemented"; return "" }

func (d *Adafruit1109Driver) SetName(n string) { _ = "STUB: not implemented"; return }

func (d *Adafruit1109Driver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (d *Adafruit1109Driver) Start() error { _ = "STUB: not implemented"; return nil }

func (d *Adafruit1109Driver) Halt() error { _ = "STUB: not implemented"; return nil }

func (d *Adafruit1109Driver) DigitalWrite(id string, val byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Adafruit1109Driver) DigitalRead(id string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *Adafruit1109Driver) SetRGB(r, g, b bool) error { _ = "STUB: not implemented"; return nil }

func (d *Adafruit1109Driver) SelectButton() (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *Adafruit1109Driver) UpButton() (uint8, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *Adafruit1109Driver) DownButton() (uint8, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *Adafruit1109Driver) LeftButton() (uint8, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *Adafruit1109Driver) RightButton() (uint8, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *Adafruit1109Driver) writePin(ap adafruit1109PortPin, val uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Adafruit1109Driver) readPin(ap adafruit1109PortPin) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (ap *adafruit1109PortPin) String() string { _ = "STUB: not implemented"; return "" }

func adafruit1109ParseID(id string) adafruit1109PortPin {
	_ = "STUB: not implemented"
	return *new(adafruit1109PortPin)
}

//nolint:gosec // TODO: fix later

func (d *Adafruit1109Driver) adafruit1109InitButton(p adafruit1109PortPin) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Adafruit1109Driver) debuglnf(format string, p ...interface{}) {
	_ = "STUB: not implemented"
	return
}
