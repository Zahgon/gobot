package bleclient

import (
	"time"

	"tinygo.org/x/bluetooth"
)

type bluetoothExtDevicer interface {
	DiscoverServices(uuids []bluetooth.UUID) ([]bluetooth.DeviceService, error)
	Disconnect() error
}

type bluetoothExtAdapterer interface {
	Enable() error
	Scan(callback func(*bluetooth.Adapter, bluetooth.ScanResult)) error
	StopScan() error
	Connect(address bluetooth.Address, params bluetooth.ConnectionParams) (bluetooth.Device, error)
}

type bluetoothExtCharacteristicer interface {
	Read(data []byte) (int, error)
	WriteWithoutResponse(p []byte) (n int, err error)
	EnableNotifications(callback func(buf []byte)) error
}

type btAdptCreatorFunc func(bluetoothExtAdapterer, bool) *btAdapter

type btAdapter struct {
	extAdapter      bluetoothExtAdapterer
	btDeviceCreator func(bluetoothExtDevicer, string, string) *btDevice
	debug           bool
}

func newBtAdapter(a bluetoothExtAdapterer, debug bool) *btAdapter {
	_ = "STUB: not implemented"
	return nil
}

func (bta *btAdapter) enable() error { _ = "STUB: not implemented"; return nil }

func (bta *btAdapter) stopScan() error { _ = "STUB: not implemented"; return nil }

func (bta *btAdapter) connect(address bluetooth.Address, devName string) (*btDevice, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (bta *btAdapter) scan(identifier string, scanTimeout time.Duration) (*bluetooth.ScanResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type btDevice struct {
	extDevice  bluetoothExtDevicer
	devAddress string
	devName    string
}

func newBtDevice(d bluetoothExtDevicer, address, name string) *btDevice {
	_ = "STUB: not implemented"
	return nil
}

func (btd *btDevice) name() string { _ = "STUB: not implemented"; return "" }

func (btd *btDevice) address() string { _ = "STUB: not implemented"; return "" }

func (btd *btDevice) discoverServices(uuids []bluetooth.UUID) ([]bluetooth.DeviceService, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (btd *btDevice) disconnect() error { _ = "STUB: not implemented"; return nil }

func readFromCharacteristic(chara bluetoothExtCharacteristicer) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func writeToCharacteristicWithoutResponse(chara bluetoothExtCharacteristicer, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func adjustNotificationsForCharacteristic(chara bluetoothExtCharacteristicer, f func(data []byte)) error {
	_ = "STUB: not implemented"
	return nil
}
