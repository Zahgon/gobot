package spi

const MCP3008DriverMaxChannel = 8

type MCP3008Driver struct {
	*Driver
}

func NewMCP3008Driver(a Connector, options ...func(Config)) *MCP3008Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MCP3008Driver) Read(channel int) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *MCP3008Driver) AnalogRead(pin string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}
