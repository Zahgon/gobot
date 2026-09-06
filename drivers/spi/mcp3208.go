package spi

const MCP3208DriverMaxChannel = 8

type MCP3208Driver struct {
	*Driver
}

func NewMCP3208Driver(a Connector, options ...func(Config)) *MCP3208Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MCP3208Driver) Read(channel int) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *MCP3208Driver) AnalogRead(pin string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}
