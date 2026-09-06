package i2c

type DRV2605Mode uint8

const (
	DRV2605ModeIntTrig     DRV2605Mode = 0x00
	DRV2605ModeExtTrigEdge DRV2605Mode = 0x01
	DRV2605ModeExtTrigLvl  DRV2605Mode = 0x02
	DRV2605ModePWMAnalog   DRV2605Mode = 0x03
	DRV2605ModeAudioVibe   DRV2605Mode = 0x04
	DRV2605ModeRealtime    DRV2605Mode = 0x05
	DRV2605ModeDiagnose    DRV2605Mode = 0x06
	DRV2605ModeAutocal     DRV2605Mode = 0x07
)

const (
	drv2605DefaultAddress = 0x5A

	drv2605RegStatus = 0x00
	drv2605RegMode   = 0x01

	drv2605Standby = 0x40

	drv2605RegRTPin    = 0x02
	drv2605RegLibrary  = 0x03
	drv2605RegWaveSeq1 = 0x04
	drv2605RegWaveSeq2 = 0x05
	drv2605RegWaveSeq3 = 0x06
	drv2605RegWaveSeq4 = 0x07
	drv2605RegWaveSeq5 = 0x08
	drv2605RegWaveSeq6 = 0x09
	drv2605RegWaveSeq7 = 0x0A
	drv2605RegWaveSeq8 = 0x0B

	drv2605RegGo            = 0x0C
	drv2605RegOverdrive     = 0x0D
	drv2605RegSustainPos    = 0x0E
	drv2605RegSustainNeg    = 0x0F
	drv2605RegBreak         = 0x10
	drv2605RegAudioCtrl     = 0x11
	drv2605RegAudioMinLevel = 0x12
	drv2605RegAudioMaxLevel = 0x13
	drv2605RegAudioMinDrive = 0x14
	drv2605RegAudioMaxDrive = 0x15
	drv2605RegRatedV        = 0x16
	drv2605RegClampV        = 0x17
	drv2605RegAutocalComp   = 0x18
	drv2605RegAutocalEmp    = 0x19
	drv2605RegFeedback      = 0x1A
	drv2605RegControl1      = 0x1B
	drv2605RegControl2      = 0x1C
	drv2605RegControl3      = 0x1D
	drv2605RegControl4      = 0x1E
	drv2605RegVBat          = 0x21
	drv2605RegLRAResoPeriod = 0x22
)

type DRV2605LDriver struct {
	*Driver
}

func NewDRV2605LDriver(c Connector, options ...func(Config)) *DRV2605LDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *DRV2605LDriver) SetMode(newMode DRV2605Mode) error { _ = "STUB: not implemented"; return nil }

func (d *DRV2605LDriver) SetStandbyMode(standby bool) error { _ = "STUB: not implemented"; return nil }

func (d *DRV2605LDriver) SelectLibrary(library uint8) error { _ = "STUB: not implemented"; return nil }

func (d *DRV2605LDriver) GetPauseWaveform(delayTime10MS uint8) uint8 {
	_ = "STUB: not implemented"
	return 0
}

func (d *DRV2605LDriver) SetSequence(waveforms []uint8) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // TODO: fix later

func (d *DRV2605LDriver) Go() error { _ = "STUB: not implemented"; return nil }

func (d *DRV2605LDriver) writeByteRegisters(regValPairs []struct{ reg, val uint8 }) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DRV2605LDriver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *DRV2605LDriver) shutdown() error { _ = "STUB: not implemented"; return nil }
