package i2c

const (
	hmc5883lDebug          = false
	hmc5883lDefaultAddress = 0x1E
)

const (
	hmc5883lRegA      = 0x00
	hmc5883lRegB      = 0x01
	hmc5883lRegMode   = 0x02
	hmc5883lAxisX     = 0x03
	hmc5883lAxisZ     = 0x05
	hmc5883lAxisY     = 0x07
	hmc5883lRegStatus = 0x09
	hmc5883lRegIdA    = 0x0A
	hmc5883lRegIdB    = 0x0B
	hmc5883lRegIdC    = 0x0C

	hmc5883lRegA_SamplesAvg1      = 0x00
	hmc5883lRegA_SamplesAvg2      = 0x01
	hmc5883lRegA_SamplesAvg4      = 0x02
	hmc5883lRegA_SamplesAvg8      = 0x03
	hmc5883lRegA_OutputRate750    = 0x00
	hmc5883lRegA_OutputRate1500   = 0x01
	hmc5883lRegA_OutputRate3000   = 0x02
	hmc5883lRegA_OutputRate7500   = 0x03
	hmc5883lRegA_OutputRate15000  = 0x04
	hmc5883lRegA_OutputRate30000  = 0x05
	hmc5883lRegA_OutputRate75000  = 0x06
	hmc5883lRegA_MeasNormal       = 0x00
	hmc5883lRegA_MeasPositiveBias = 0x01
	hmc5883lRegA_MeasNegativeBias = 0x02

	hmc5883lRegB_Gain1370 = 0x00
	hmc5883lRegB_Gain1090 = 0x01
	hmc5883lRegB_Gain820  = 0x02
	hmc5883lRegB_Gain660  = 0x03
	hmc5883lRegB_Gain440  = 0x04
	hmc5883lRegB_Gain390  = 0x05
	hmc5883lRegB_Gain330  = 0x06
	hmc5883lRegB_Gain230  = 0x07

	hmc5883lRegM_Continuous = 0x00
	hmc5883lRegM_Single     = 0x01
	hmc5883lRegM_Idle       = 0x10
)

type HMC5883LDriver struct {
	*Driver

	samplesAvg      uint8
	outputRate      uint32
	applyBias       int8
	measurementMode int
	gain            float64
}

var hmc5883lSamplesAvgBits = map[uint8]int{
	1: hmc5883lRegA_SamplesAvg1,
	2: hmc5883lRegA_SamplesAvg2,
	4: hmc5883lRegA_SamplesAvg4,
	8: hmc5883lRegA_SamplesAvg8,
}

var hmc5883lOutputRateBits = map[uint32]int{
	750:   hmc5883lRegA_OutputRate750,
	1500:  hmc5883lRegA_OutputRate1500,
	3000:  hmc5883lRegA_OutputRate3000,
	7500:  hmc5883lRegA_OutputRate7500,
	15000: hmc5883lRegA_OutputRate15000,
	30000: hmc5883lRegA_OutputRate30000,
	75000: hmc5883lRegA_OutputRate75000,
}

var hmc5883lMeasurementFlowBits = map[int8]int{
	0:  hmc5883lRegA_MeasNormal,
	1:  hmc5883lRegA_MeasPositiveBias,
	-1: hmc5883lRegA_MeasNegativeBias,
}

var hmc5883lGainBits = map[float64]int{
	1370.0: hmc5883lRegB_Gain1370,
	1090.0: hmc5883lRegB_Gain1090,
	820.0:  hmc5883lRegB_Gain820,
	660.0:  hmc5883lRegB_Gain660,
	440.0:  hmc5883lRegB_Gain440,
	390.0:  hmc5883lRegB_Gain390,
	330.0:  hmc5883lRegB_Gain330,
	230.0:  hmc5883lRegB_Gain230,
}

func NewHMC5883LDriver(c Connector, options ...func(Config)) *HMC5883LDriver {
	_ = "STUB: not implemented"
	return nil
}

func WithHMC5883LSamplesAveraged(val int) func(Config) { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

func WithHMC5883LDataOutputRate(val int) func(Config) { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

func WithHMC5883LApplyBias(val int) func(Config) { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

func WithHMC5883LGain(val int) func(Config) { _ = "STUB: not implemented"; return nil }

//nolint:nonamedreturns // is sufficient here
func (d *HMC5883LDriver) Read() (x float64, y float64, z float64, err error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, nil
}

func (d *HMC5883LDriver) Heading() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

//nolint:nonamedreturns // sufficient here
func (d *HMC5883LDriver) readRawData() (x int16, y int16, z int16, err error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, nil
}

func (d *HMC5883LDriver) initialize() error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

func hmc5883lValidateSamplesAveraged(samplesAvg int) error {
	_ = "STUB: not implemented"
	//nolint:gosec // TODO: fix later
	return nil
}

func hmc5883lValidateOutputRate(outputRate int) error {
	_ = "STUB: not implemented"
	//nolint:gosec // TODO: fix later
	return nil
}

func hmc5883lValidateApplyBias(applyBias int) error {
	_ = "STUB: not implemented"
	//nolint:gosec // TODO: fix later
	return nil
}

func hmc5883lValidateGain(gain int) error { _ = "STUB: not implemented"; return nil }
