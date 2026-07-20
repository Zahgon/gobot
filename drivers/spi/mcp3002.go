package spi

const MCP3002DriverMaxChannel = 2

type MCP3002Driver struct {
	*Driver
}

func NewMCP3002Driver(a Connector, options ...func(Config)) *MCP3002Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MCP3002Driver) Read(channel int) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *MCP3002Driver) AnalogRead(pin string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}
