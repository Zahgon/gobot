package i2c

import (
	"time"
)

const ads1x15DefaultAddress = 0x48

const (
	ads1x15Debug          = false
	ads1x15WaitMaxCount   = 200
	ads1x15FullScaleValue = 0x7FFF
)

const (
	ads1x15PointerConversion    = 0x00
	ads1x15PointerConfig        = 0x01
	ads1x15PointerLowThreshold  = 0x02
	ads1x15PointerHighThreshold = 0x03

	ads1x15ConfigCompQueDisable = 0x0003
	ads1x15ConfigCompLatching   = 0x0004
	ads1x15ConfigCompActiveHigh = 0x0008
	ads1x15ConfigCompWindow     = 0x0010

	ads1x15ConfigModeContinuous = 0x0000
	ads1x15ConfigModeSingle     = 0x0100
	ads1x15ConfigOsSingle       = 0x8000
	ads1x15ConfigMuxOffset      = 12
	ads1x15ConfigPgaOffset      = 9
)

type ads1x15ChanCfg struct {
	gain     int
	dataRate int
}

type ADS1x15Driver struct {
	*Driver

	dataRates        map[int]uint16
	channelCfgs      map[int]*ads1x15ChanCfg
	waitOnlyOneCycle bool
}

var ads1x15FullScaleRange = map[int]float64{
	0: 6.144,
	1: 4.096,
	2: 2.048,
	3: 1.024,
	4: 0.512,
	5: 0.256,
	6: 0.256,
	7: 0.256,
}

func NewADS1015Driver(a Connector, options ...func(Config)) *ADS1x15Driver {
	_ = "STUB: not implemented"
	return nil
}

func NewADS1115Driver(a Connector, options ...func(Config)) *ADS1x15Driver {
	_ = "STUB: not implemented"
	return nil
}

func newADS1x15Driver(c Connector, name string, drs map[int]uint16, ddr int, options ...func(Config)) *ADS1x15Driver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

func WithADS1x15BestGainForVoltage(voltage float64) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithADS1x15ChannelBestGainForVoltage(channel int, voltage float64) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithADS1x15Gain(val int) func(Config) { _ = "STUB: not implemented"; return nil }

func WithADS1x15ChannelGain(channel int, val int) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithADS1x15DataRate(val int) func(Config) { _ = "STUB: not implemented"; return nil }

func WithADS1x15ChannelDataRate(channel int, val int) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithADS1x15WaitSingleCycle() func(Config) { _ = "STUB: not implemented"; return nil }

func (d *ADS1x15Driver) ReadDifferenceWithDefaults(diff int) (float64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *ADS1x15Driver) ReadDifference(diff int, gain int, dataRate int) (float64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *ADS1x15Driver) ReadWithDefaults(channel int) (float64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *ADS1x15Driver) Read(channel int, gain int, dataRate int) (float64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *ADS1x15Driver) AnalogRead(pin string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *ADS1x15Driver) readVoltage(channel int, channelOffset int, gain int, dataRate int) (float64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *ADS1x15Driver) rawRead(channel int, channelOffset int, gain int, dataRate int) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

func (d *ADS1x15Driver) checkChannel(channel int) error { _ = "STUB: not implemented"; return nil }

func (d *ADS1x15Driver) waitForConversionFinished(delay time.Duration) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *ADS1x15Driver) writeWordBigEndian(reg uint8, val uint16) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *ADS1x15Driver) readWordBigEndian(reg uint8) (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *ADS1x15Driver) setChannelDataRates(ddr int) { _ = "STUB: not implemented"; return }

func (d *ADS1x15Driver) setChannelGains(gain int) { _ = "STUB: not implemented"; return }

func ads1x15GetFullScaleRange(gain int) (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func ads1x15GetDataRateBits(dataRates map[int]uint16, dataRate int) (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func ads1x15BestGainForVoltage(voltage float64) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}
