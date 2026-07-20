package spi

const MCP3304DriverMaxChannel = 8

type MCP3304Driver struct {
	*Driver
}

func NewMCP3304Driver(a Connector, options ...func(Config)) *MCP3304Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MCP3304Driver) Read(channel int) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *MCP3304Driver) AnalogRead(pin string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}
