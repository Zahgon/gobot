package spi

const MCP3202DriverMaxChannel = 2

type MCP3202Driver struct {
	*Driver
}

func NewMCP3202Driver(a Connector, options ...func(Config)) *MCP3202Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MCP3202Driver) Read(channel int) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *MCP3202Driver) AnalogRead(pin string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}
