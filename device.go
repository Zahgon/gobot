package gobot

type JSONDevice struct {
	Name       string   `json:"name"`
	Driver     string   `json:"driver"`
	Connection string   `json:"connection"`
	Commands   []string `json:"commands"`
}

func NewJSONDevice(device Device) *JSONDevice { _ = "STUB: not implemented"; return nil }

type Device Driver

type Devices []Device

func (d *Devices) Len() int { _ = "STUB: not implemented"; return 0 }

func (d *Devices) Each(f func(Device)) { _ = "STUB: not implemented"; return }

func (d *Devices) Start() error { _ = "STUB: not implemented"; return nil }

func (d *Devices) Halt() error { _ = "STUB: not implemented"; return nil }
