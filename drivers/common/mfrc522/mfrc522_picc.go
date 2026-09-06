//nolint:lll // ok here
package mfrc522

const piccDebug = false

const (
	piccCommandRequestA = 0x26
	piccCommandWakeUpA  = 0x52

	piccCommandCascadeLevel1 = 0x93
	piccCommandCascadeLevel2 = 0x95
	piccCommandCascadeLevel3 = 0x97
	piccCascadeTag           = 0x88
	piccUIDNotComplete       = 0x04

	piccCommandHLTA = 0x50
	piccCommandRATS = 0xE0

	piccCommandMFRegAUTHRegKEYRegA = 0x60
	piccCommandMFRegAUTHRegKEYRegB = 0x61

	piccCommandMFRegREAD = 0x30

	piccCommandMFRegWRITE     = 0xA0
	piccWriteAck              = 0x0A
	piccCommandMFRegDECREMENT = 0xC0
	piccCommandMFRegINCREMENT = 0xC1
	piccCommandMFRegRESTORE   = 0xC2
	piccCommandMFRegTRANSFER  = 0xB0
)

const piccReadWriteAuthBlock = uint8(11)

var (
	piccKey                = []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}
	piccUserBlockAddresses = []byte{8, 9, 10}
)

var piccCardFromSak = map[uint8]string{
	0x08: "Classic 1K, Plus 2K-SE-1K(SL1)", 0x18: "Classic 4K, Plus 4K(SL1)",
	0x10: "Plus 2K(SL2)", 0x11: "Plus 4K(SL2)", 0x20: "Plus 2K-SE-1K(SL3), Plus 4K(SL3)",
}

func (d *MFRC522Common) IsCardPresent() error { _ = "STUB: not implemented"; return nil }

func (d *MFRC522Common) ReadText() (string, error) { _ = "STUB: not implemented"; return "", nil }

func (d *MFRC522Common) WriteText(text string) error { _ = "STUB: not implemented"; return nil }

func (d *MFRC522Common) piccHalt() error { _ = "STUB: not implemented"; return nil }

func (d *MFRC522Common) piccWrite(block uint8, blockData []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *MFRC522Common) piccRead(block uint8) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *MFRC522Common) piccAuthenticate(address uint8, key []byte, uid []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *MFRC522Common) piccActivate() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (d *MFRC522Common) piccRequest(reqMode uint8, answer []byte) error {
	_ = "STUB: not implemented"
	return nil
}
