package aio

type thermalZoneOptionApplier interface {
	apply(cfg *thermalZoneConfiguration)
}

type thermalZoneConfiguration struct {
	scaleUnit func(float64) float64
}

type thermalZoneUnitscalerOption struct {
	unitscaler func(float64) float64
}

type ThermalZoneDriver struct {
	*AnalogSensorDriver

	thermalZoneCfg *thermalZoneConfiguration
}

func NewThermalZoneDriver(a AnalogReader, zoneID string, opts ...interface{}) *ThermalZoneDriver {
	_ = "STUB: not implemented"
	return nil
}

func WithFahrenheit() thermalZoneOptionApplier {
	_ = "STUB: not implemented"
	return *new(thermalZoneOptionApplier)
}

func (d *ThermalZoneDriver) thermalZoneRead() (int, float64, error) {
	_ = "STUB: not implemented"
	return 0, 0, nil
}

func (o thermalZoneUnitscalerOption) apply(cfg *thermalZoneConfiguration) {
	_ = "STUB: not implemented"
	return
}
