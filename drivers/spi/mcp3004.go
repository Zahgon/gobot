package spi

const MCP3004DriverMaxChannel = 4

type MCP3004Driver struct {
	*Driver
}

func NewMCP3004Driver(a Connector, options ...func(Config)) *MCP3004Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MCP3004Driver) Read(channel int) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *MCP3004Driver) AnalogRead(pin string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}
