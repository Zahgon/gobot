package i2c

const (
	TSL2561AddressLow = 0x29

	TSL2561AddressFloat = 0x39

	TSL2561AddressHigh = 0x49

	tsl2561CommandBit = 0x80
	tsl2561ClearBit   = 0x40
	tsl2561WordBit    = 0x20
	tsl2561BlockBit   = 0x10

	tsl2561ControlPowerOn  = 0x03
	tsl2561ControlPowerOff = 0x00

	tsl2561LuxLuxScale     = 14
	tsl2561LuxRatioScale   = 9
	tsl2561LuxChScale      = 10
	tsl2561LuxCHScaleTInt0 = 0x7517
	tsl2561LuxChScaleTInt1 = 0x0FE7

	tsl2561LuxK1T = 0x0040
	tsl2561LuxB1T = 0x01f2
	tsl2561LuxM1T = 0x01be
	tsl2561LuxK2T = 0x0080
	tsl2561LuxB2T = 0x0214
	tsl2561LuxM2T = 0x02d1
	tsl2561LuxK3T = 0x00c0
	tsl2561LuxB3T = 0x023f
	tsl2561LuxM3T = 0x037b
	tsl2561LuxK4T = 0x0100
	tsl2561LuxB4T = 0x0270
	tsl2561LuxM4T = 0x03fe
	tsl2561LuxK5T = 0x0138
	tsl2561LuxB5T = 0x016f
	tsl2561LuxM5T = 0x01fc
	tsl2561LuxK6T = 0x019a
	tsl2561LuxB6T = 0x00d2
	tsl2561LuxM6T = 0x00fb
	tsl2561LuxK7T = 0x029a
	tsl2561LuxB7T = 0x0018
	tsl2561LuxM7T = 0x0012
	tsl2561LuxK8T = 0x029a
	tsl2561LuxB8T = 0x0000
	tsl2561LuxM8T = 0x0000

	tsl2561AgcTHi13MS  = 4850
	tsl2561AgcTLo13MS  = 100
	tsl2561AgcTHi101MS = 36000
	tsl2561AgcTLo101MS = 200
	tsl2561AgcTHi402MS = 63000
	tsl2561AgcTLo402MS = 500

	tsl2561Clipping13MS  = 4900
	tsl2561Clipping101MS = 37000
	tsl2561Clipping402MS = 65000
)

const (
	tsl2561RegisterControl         = 0x00
	tsl2561RegisterTiming          = 0x01
	tsl2561RegisterThreshholdLLow  = 0x02
	tsl2561RegisterThreshholdLHigh = 0x03
	tsl2561RegisterThreshholdHLow  = 0x04
	tsl2561RegisterThreshholdHHigh = 0x05
	tsl2561RegisterInterrupt       = 0x06
	tsl2561RegisterCRC             = 0x08
	tsl2561RegisterID              = 0x0A
	tsl2561RegisterChan0Low        = 0x0C
	tsl2561RegisterChan0High       = 0x0D
	tsl2561RegisterChan1Low        = 0x0E
	tsl2561RegisterChan1High       = 0x0F
)

type TSL2561IntegrationTime int

const (
	TSL2561IntegrationTime13MS TSL2561IntegrationTime = iota

	TSL2561IntegrationTime101MS

	TSL2561IntegrationTime402MS
)

type TSL2561Gain int

const (
	TSL2561Gain1X TSL2561Gain = 0x00

	TSL2561Gain16X = 0x10
)

type TSL2561Driver struct {
	*Driver

	autoGain        bool
	gain            TSL2561Gain
	integrationTime TSL2561IntegrationTime
}

func NewTSL2561Driver(c Connector, options ...func(Config)) *TSL2561Driver {
	_ = "STUB: not implemented"
	return nil
}

func WithTSL2561Gain1X(c Config) { _ = "STUB: not implemented"; return }

func WithTSL2561Gain16X(c Config) { _ = "STUB: not implemented"; return }

func WithTSL2561AutoGain(c Config) { _ = "STUB: not implemented"; return }

func withTSL2561IntegrationTime(iTime TSL2561IntegrationTime) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithTSL2561IntegrationTime13MS(c Config) { _ = "STUB: not implemented"; return }

func WithTSL2561IntegrationTime101MS(c Config) { _ = "STUB: not implemented"; return }

func WithTSL2561IntegrationTime402MS(c Config) { _ = "STUB: not implemented"; return }

func (d *TSL2561Driver) SetIntegrationTime(time TSL2561IntegrationTime) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // TODO: fix later

func (d *TSL2561Driver) SetGain(gain TSL2561Gain) error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

func (d *TSL2561Driver) GetLuminocity() (uint16, uint16, error) {
	_ = "STUB: not implemented"
	return 0, 0, nil
}

func (d *TSL2561Driver) CalculateLux(broadband uint16, ir uint16) uint32 {
	_ = "STUB: not implemented"
	return 0
}

func (d *TSL2561Driver) enable() error { _ = "STUB: not implemented"; return nil }

func (d *TSL2561Driver) disable() error { _ = "STUB: not implemented"; return nil }

func (d *TSL2561Driver) getData() (uint16, uint16, error) {
	_ = "STUB: not implemented"
	return 0, 0, nil
}

//nolint:nonamedreturns // is sufficient here
func (d *TSL2561Driver) getHiLo() (hi, lo uint16) { _ = "STUB: not implemented"; return 0, 0 }

//nolint:nonamedreturns // is sufficient here
func (d *TSL2561Driver) getClipScaling() (clipThreshold uint16, chScale uint32) {
	_ = "STUB: not implemented"
	return 0, 0
}

//nolint:nonamedreturns // is sufficient here
func (d *TSL2561Driver) getBM(ratio uint32) (b uint32, m uint32) {
	_ = "STUB: not implemented"
	return 0, 0
}

func (d *TSL2561Driver) waitForADC() { _ = "STUB: not implemented"; return }

func (d *TSL2561Driver) initialize() error { _ = "STUB: not implemented"; return nil }
