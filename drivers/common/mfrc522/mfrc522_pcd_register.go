//nolint:lll // ok here
package mfrc522

const (
	regCommand = 0x01

	commandRegIdle             = 0x00
	commandRegMem              = 0x01
	commandRegGenerateRandomID = 0x02
	commandRegCalcCRC          = 0x03
	commandRegTransmit         = 0x04

	commandRegTransceive = 0x0C

	commandRegMFAuthent = 0x0E
	commandRegSoftReset = 0x0F

	commandRegPowerDownBit = 0x10
	commandRegRcvOffBit    = 0x20
)

const (
	regComIEn = 0x02

	comIEnRegReset         = 0x80
	comIEnRegTimerIEnBit   = 0x01
	comIEnRegErrIEnBit     = 0x02
	comIEnRegLoAlertIEnBit = 0x04
	comIEnRegHiAlertIEnBit = 0x08
	comIEnRegIdleIEnBit    = 0x10
	comIEnRegRxIEnBit      = 0x20
	comIEnRegTxIEnBit      = 0x40

	comIEnRegIRqInv = 0x80
)

const ()

const (
	regComIrq = 0x04

	comIrqRegReset         = 0x14
	comIrqRegClearAll      = 0x7F
	comIrqRegTimerIRqBit   = 0x01
	comIrqRegErrIRq1anyBit = 0x02

	comIrqRegIdleIRqBit = 0x10

	comIrqRegRxIRqBit = 0x20
	comIrqRegTxIRqBit = 0x40
)

const (
	regDivIrq = 0x05

	divIrqRegCRCIRqBit = 0x04
)

const (
	regError = 0x06

	errorRegProtocolErrBit = 0x01

	errorRegParityErrBit = 0x02

	errorRegCRCErrBit = 0x04

	errorRegCollErrBit = 0x08

	errorRegBufferOvflBit = 0x10

	errorRegTempErrBit = 0x40

	errorRegWrErrBit = 0x80
)

const ()

const (
	regStatus2 = 0x08

	status2RegMFCrypto1OnBit = 0x08
)

const (
	regFIFOData = 0x09
)

const (
	regFIFOLevel = 0x0A

	fifoLevelRegFlushBufferBit = 0x80
)

const ()

const (
	regControl = 0x0C

	controlRegRxLastBits = 0x07
)

const (
	regBitFraming = 0x0D

	bitFramingRegReset = 0x00

	bitFramingRegTxLastBits = 0x07

	bitFramingRegStartSendBit = 0x80
)

const (
	regColl = 0x0E

	collRegValuesAfterCollBit = 0x80
)

const (
	regMode = 0x11

	modeRegCRCPreset0000 = 0x00
	modeRegCRCPreset6363 = 0x01
	modeRegCRCPresetA671 = 0x10
	modeRegCRCPresetFFFF = 0x11

	modeRegPolMFinBit = 0x08

	modeRegTxWaitRFBit = 0x20
)

const (
	regTxMode = 0x12
	regRxMode = 0x13

	rxtxModeRegReset = 0x00
)

const (
	regTxControl = 0x14

	txControlRegTx1RFEn1outputBit = 0x01

	txControlRegTx2RFEn1outputBit = 0x02
)

const (
	regTxASK = 0x15

	txASKRegForce100ASKBit = 0x40
)

const (
	regCRCResultH = 0x21
	regCRCResultL = 0x22
)

const (
	regModWidth = 0x24

	modWidthRegReset = 0x26
)

const (
	regRFCfg = 0x26

	rfcCfgRegRxGain18dB  = 0x00
	rfcCfgRegRxGain23dB  = 0x10
	rfcCfgRegRxGain018dB = 0x20
	rfcCfgRegRxGain023dB = 0x30
	rfcCfgRegRxGain33dB  = 0x40
	rfcCfgRegRxGain38dB  = 0x50
	rfcCfgRegRxGain43dB  = 0x60
	rfcCfgRegRxGain48dB  = 0x70
)

const ()

const (
	regTMode      = 0x2A
	regTPrescaler = 0x2B

	tModeRegTAutoBit = 0x80
)

const (
	regTReloadH = 0x2C
	regTReloadL = 0x2D

	tReloadRegReset      = 0x0000
	tReloadRegValue25ms  = 0x03E8
	tReloadRegValue833ms = 0x001E
)

const (
	regTestSel1     = 0x31
	regTestSel2     = 0x32
	regTestPinEn    = 0x33
	regTestPinValue = 0x34
	regTestBus      = 0x35
	regAutoTest     = 0x36
	regVersion      = 0x37
	regAnalogTest   = 0x38
	regTestDAC1     = 0x39
	regTestDAC2     = 0x3A
	regTestADC      = 0x3B
)
