package spi

const MCP3204DriverMaxChannel = 4

type MCP3204Driver struct {
	*Driver
}

func NewMCP3204Driver(a Connector, options ...func(Config)) *MCP3204Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MCP3204Driver) Read(channel int) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *MCP3204Driver) AnalogRead(pin string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}
