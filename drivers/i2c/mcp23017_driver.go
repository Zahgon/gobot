package i2c

import (
	"gobot.io/x/gobot/v2"
)

const mcp23017DefaultAddress = 0x20

const mcp23017Debug = false

type port struct {
	IODIR   uint8
	IPOL    uint8
	GPINTEN uint8
	DEFVAL  uint8

	INTCON uint8
	IOCON  uint8
	GPPU   uint8
	INTF   uint8
	INTCAP uint8
	GPIO   uint8
	OLAT   uint8
}

type bank struct {
	portA port
	portB port
}

type mcp23017Config struct {
	bank   uint8
	mirror uint8
	seqop  uint8
	disslw uint8
	haen   uint8
	odr    uint8
	intpol uint8
}

type mcp23017Behavior struct {
	forceRefresh bool
	autoIODirOff bool
}

type MCP23017Driver struct {
	*Driver
	gobot.Eventer

	mcpConf  mcp23017Config
	mcpBehav mcp23017Behavior
}

func NewMCP23017Driver(c Connector, options ...func(Config)) *MCP23017Driver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

func WithMCP23017Bank(val uint8) func(Config) { _ = "STUB: not implemented"; return nil }

func WithMCP23017Mirror(val uint8) func(Config) { _ = "STUB: not implemented"; return nil }

func WithMCP23017Seqop(val uint8) func(Config) { _ = "STUB: not implemented"; return nil }

func WithMCP23017Disslw(val uint8) func(Config) { _ = "STUB: not implemented"; return nil }

func WithMCP23017Haen(val uint8) func(Config) { _ = "STUB: not implemented"; return nil }

func WithMCP23017Odr(val uint8) func(Config) { _ = "STUB: not implemented"; return nil }

func WithMCP23017Intpol(val uint8) func(Config) { _ = "STUB: not implemented"; return nil }

func WithMCP23017ForceRefresh(val uint8) func(Config) { _ = "STUB: not implemented"; return nil }

func WithMCP23017AutoIODirOff(val uint8) func(Config) { _ = "STUB: not implemented"; return nil }

func (d *MCP23017Driver) SetPinMode(pin uint8, portStr string, val uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *MCP23017Driver) SetPullUp(pin uint8, portStr string, val uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *MCP23017Driver) SetGPIOPolarity(pin uint8, portStr string, val uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *MCP23017Driver) WriteGPIO(pin uint8, portStr string, val uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *MCP23017Driver) ReadGPIO(pin uint8, portStr string) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *MCP23017Driver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *MCP23017Driver) writePin(reg uint8, pin uint8, state bitState) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

func (d *MCP23017Driver) readReg(reg uint8) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *MCP23017Driver) getPort(portStr string) port { _ = "STUB: not implemented"; return *new(port) }

func (d *MCP23017Driver) getRegName(reg uint8) string { _ = "STUB: not implemented"; return "" }

func (dc *mcp23017Config) getUint8Value() uint8 { _ = "STUB: not implemented"; return 0 }

func mcp23017GetBank(bnk uint8) bank { _ = "STUB: not implemented"; return *new(bank) }
