package onewire

const (
	ds18b20DefaultResolution     = 12
	ds18b20DefaultConversionTime = 750

	temperatureCommand = "temperature"
	extPowerCommand    = "ext_power"
	resolutionCommand  = "resolution"
	convTimeCommand    = "conv_time"
)

type ds18b20OptionApplier interface {
	apply(cfg *ds18b20Configuration)
}

type ds18b20Configuration struct {
	scaleUnit      func(int) float32
	resolution     uint8
	conversionTime uint16
}

type ds18b20UnitscalerOption struct {
	unitscaler func(int) float32
}

type ds18b20ResolutionOption uint8

type ds18b20ConversionTimeOption uint16

type DS18B20Driver struct {
	*driver

	ds18b20Cfg *ds18b20Configuration
}

func NewDS18B20Driver(a connector, serialNumber uint64, opts ...interface{}) *DS18B20Driver {
	_ = "STUB: not implemented"
	return nil
}

func WithFahrenheit() ds18b20OptionApplier {
	_ = "STUB: not implemented"
	return *new(ds18b20OptionApplier)
}

func WithResolution(resolution uint8) ds18b20OptionApplier {
	_ = "STUB: not implemented"
	return *new(ds18b20OptionApplier)
}

func WithConversionTime(conversionTime uint16) ds18b20OptionApplier {
	_ = "STUB: not implemented"
	return *new(ds18b20OptionApplier)
}

func (d *DS18B20Driver) Temperature() (float32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *DS18B20Driver) Resolution() (uint8, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *DS18B20Driver) IsExternalPowered() (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (d *DS18B20Driver) ConversionTime() (uint16, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *DS18B20Driver) DebugConversionTime(start, end uint16, stepwide uint16, skipInvalid bool) {
	_ = "STUB: not implemented"
	return
}

func (d *DS18B20Driver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *DS18B20Driver) shutdown() error { _ = "STUB: not implemented"; return nil }

func (o ds18b20UnitscalerOption) apply(cfg *ds18b20Configuration) {
	_ = "STUB: not implemented"
	return
}

func (o ds18b20ResolutionOption) apply(cfg *ds18b20Configuration) {
	_ = "STUB: not implemented"
	return
}

func (o ds18b20ConversionTimeOption) apply(cfg *ds18b20Configuration) {
	_ = "STUB: not implemented"
	return
}
