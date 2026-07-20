package i2c

type INA3221Channel uint8

const (
	ina3221DefaultAddress             = 0x40
	ina3221Read               uint8   = 0x01
	ina3221RegConfig          uint8   = 0x00
	ina3221ConfigReset        uint16  = 0x8000
	ina3221ConfigEnableChan1  uint16  = 0x4000
	ina3221ConfigEnableChan2  uint16  = 0x2000
	ina3221ConfigEnableChan3  uint16  = 0x1000
	ina3221ConfigAvg2         uint16  = 0x0800
	ina3221ConfigAvg1         uint16  = 0x0400
	ina3221ConfigAvg0         uint16  = 0x0200
	ina3221ConfigVBusCT2      uint16  = 0x0100
	ina3221ConfigVBusCT1      uint16  = 0x0080
	ina3221ConfigVBusCT0      uint16  = 0x0040
	ina3221ConfigVShCT2       uint16  = 0x0020
	ina3221ConfigVShCT1       uint16  = 0x0010
	ina3221ConfigVShCT0       uint16  = 0x0008
	ina3221ConfigMode2        uint16  = 0x0004
	ina3221ConfigMode1        uint16  = 0x0002
	ina3221ConfigMode0        uint16  = 0x0001
	ina3221RegShuntVoltage1   uint8   = 0x01
	ina3221RegBusVoltage1     uint8   = 0x02
	ina3221ShuntResistorValue float64 = 0.1

	INA3221Channel1 INA3221Channel = 1
	INA3221Channel2 INA3221Channel = 2
	INA3221Channel3 INA3221Channel = 3
)

type INA3221Driver struct {
	*Driver
}

func NewINA3221Driver(c Connector, options ...func(Config)) *INA3221Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *INA3221Driver) GetBusVoltage(channel INA3221Channel) (float64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *INA3221Driver) GetShuntVoltage(channel INA3221Channel) (float64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *INA3221Driver) GetCurrent(channel INA3221Channel) (float64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *INA3221Driver) GetLoadVoltage(channel INA3221Channel) (float64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *INA3221Driver) getBusVoltageRaw(channel INA3221Channel) (int16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

//nolint:gosec // TODO: fix later

func (d *INA3221Driver) getShuntVoltageRaw(channel INA3221Channel) (int16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

//nolint:gosec // TODO: fix later

func (d *INA3221Driver) readWordFromRegister(reg uint8) (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *INA3221Driver) initialize() error { _ = "STUB: not implemented"; return nil }
