package i2c

type CCS811DriveMode uint8

const (
	CCS811DriveModeIdle  CCS811DriveMode = 0x00
	CCS811DriveMode1Sec  CCS811DriveMode = 0x01
	CCS811DriveMode10Sec CCS811DriveMode = 0x02
	CCS811DriveMode60Sec CCS811DriveMode = 0x03
	CCS811DriveMode250MS CCS811DriveMode = 0x04
)

const (
	ccs811DefaultAddress = 0x5A

	ccs811RegStatus = 0x00

	ccs811RegMeasMode = 0x01

	ccs811RegAlgResultData = 0x02

	ccs811RegNtc = 0x06

	ccs811RegSwReset = 0xFF

	ccs811RegHwID = 0x20

	ccs811RegHwVersion = 0x21

	ccs811RegFwBootVersion = 0x23

	ccs811RegFwAppVersion = 0x24

	ccs811RegAppStart = 0xF4

	ccs811HwIDCode = 0x81
)

var ccs811SwResetSequence = []byte{0x11, 0xE5, 0x72, 0x8A}

type CCS811Status struct {
	HasError byte

	DataReady byte

	AppValid byte

	FwMode byte
}

func NewCCS811Status(data uint8) *CCS811Status { _ = "STUB: not implemented"; return nil }

type CCS811MeasMode struct {
	intThresh uint8

	intDataRdy uint8

	driveMode CCS811DriveMode
}

func NewCCS811MeasMode() *CCS811MeasMode { _ = "STUB: not implemented"; return nil }

func (mm *CCS811MeasMode) GetMeasMode() byte { _ = "STUB: not implemented"; return 0 }

type CCS811Driver struct {
	*Driver

	measMode           *CCS811MeasMode
	ntcResistanceValue uint32
}

func NewCCS811Driver(c Connector, options ...func(Config)) *CCS811Driver {
	_ = "STUB: not implemented"
	return nil
}

func WithCCS811MeasMode(mode CCS811DriveMode) func(Config) { _ = "STUB: not implemented"; return nil }

func WithCCS811NTCResistance(val uint32) func(Config) { _ = "STUB: not implemented"; return nil }

func (d *CCS811Driver) GetHardwareVersion() (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *CCS811Driver) GetFirmwareBootVersion() (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *CCS811Driver) GetFirmwareAppVersion() (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *CCS811Driver) GetStatus() (*CCS811Status, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *CCS811Driver) GetTemperature() (float32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *CCS811Driver) GetGasData() (uint16, uint16, error) {
	_ = "STUB: not implemented"
	return 0, 0, nil
}

func (d *CCS811Driver) HasData() (bool, error) { _ = "STUB: not implemented"; return false, nil }

func (d *CCS811Driver) EnableExternalInterrupt() error { _ = "STUB: not implemented"; return nil }

func (d *CCS811Driver) DisableExternalInterrupt() error { _ = "STUB: not implemented"; return nil }

func (d *CCS811Driver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *CCS811Driver) resetDevice() error { _ = "STUB: not implemented"; return nil }

func (d *CCS811Driver) startApp() error { _ = "STUB: not implemented"; return nil }

func (d *CCS811Driver) updateMeasMode() error { _ = "STUB: not implemented"; return nil }
