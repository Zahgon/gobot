package ble

import (
	"gobot.io/x/gobot/v2"
)

const (
	deviceInformationModelNumberCharaShort      = "2a24"
	deviceInformationFirmwareRevisionCharaShort = "2a26"
	deviceInformationHardwareRevisionCharaShort = "2a27"
	deviceInformationManufacturerNameCharaShort = "2a29"
	deviceInformationPnPIdCharaShort            = "2a50"
)

type DeviceInformationDriver struct {
	*Driver
	gobot.Eventer
}

func NewDeviceInformationDriver(a gobot.BLEConnector, opts ...OptionApplier) *DeviceInformationDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *DeviceInformationDriver) GetModelNumber() (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (d *DeviceInformationDriver) GetFirmwareRevision() (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (d *DeviceInformationDriver) GetHardwareRevision() (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (d *DeviceInformationDriver) GetManufacturerName() (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (d *DeviceInformationDriver) GetPnPId() (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
