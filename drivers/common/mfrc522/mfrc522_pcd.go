package mfrc522

import (
	"time"
)

const (
	pcdDebug = false
	initTime = 50 * time.Millisecond

	antennaOnTime = 10 * time.Millisecond
)

type busConnection interface {
	ReadByteData(reg byte) (byte, error)
	WriteByteData(reg byte, data byte) error
}

var versions = map[uint8]string{
	0x12: "Counterfeit", 0x88: "FM17522", 0x89: "FM17522E",
	0x90: "MFRC522 0.0", 0x91: "MFRC522 1.0", 0x92: "MFRC522 2.0", 0xB2: "FM17522 1",
}

type MFRC522Common struct {
	connection      busConnection
	firstCardAccess bool
}

func NewMFRC522Common() *MFRC522Common { _ = "STUB: not implemented"; return nil }

func (d *MFRC522Common) Initialize(c busConnection) error { _ = "STUB: not implemented"; return nil }

func (d *MFRC522Common) PrintReaderVersion() error { _ = "STUB: not implemented"; return nil }

func (d *MFRC522Common) getVersion() (uint8, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *MFRC522Common) switchAntenna(targetState bool) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *MFRC522Common) setAntennaGain(val uint8) error { _ = "STUB: not implemented"; return nil }

func (d *MFRC522Common) softReset() error { _ = "STUB: not implemented"; return nil }

func (d *MFRC522Common) stopCrypto1() error { _ = "STUB: not implemented"; return nil }

func (d *MFRC522Common) communicateWithPICC(command uint8, sendData []byte, backData []byte, txLastBits uint8,
	checkCRC bool,
) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // TODO: fix later

func (d *MFRC522Common) calculateCRC(data []byte, result []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *MFRC522Common) writeFifo(fifoData []byte) error { _ = "STUB: not implemented"; return nil }

func (d *MFRC522Common) readFifo(backData []byte) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

func (d *MFRC522Common) getFirstError(errorRegValue uint8) error {
	_ = "STUB: not implemented"
	return nil
}
