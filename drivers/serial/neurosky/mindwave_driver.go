package neurosky

import (
	"bytes"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/serial"
)

type mindWaveSerialAdaptor interface {
	gobot.Adaptor
	serial.SerialReader
}

const (
	mindWaveBTSync byte = 0xAA

	mindWaveCodeEx byte = 0x55

	mindWaveCodeSignalQuality byte = 0x02

	mindWaveCodeAttention byte = 0x04

	mindWaveCodeMeditation byte = 0x05

	mindWaveCodeBlink byte = 0x16

	mindWaveCodeWave byte = 0x80

	mindWaveCodeAsicEEG byte = 0x83

	ExtendedEvent   = "extended"
	SignalEvent     = "signal"
	AttentionEvent  = "attention"
	MeditationEvent = "meditation"
	BlinkEvent      = "blink"
	WaveEvent       = "wave"
	EEGEvent        = "eeg"
	ErrorEvent      = "error"
)

type MindWaveDriver struct {
	*serial.Driver
	gobot.Eventer
}

type MindWaveEEGData struct {
	Delta    int
	Theta    int
	LoAlpha  int
	HiAlpha  int
	LoBeta   int
	HiBeta   int
	LoGamma  int
	MidGamma int
}

func NewMindWaveDriver(a mindWaveSerialAdaptor, opts ...serial.OptionApplier) *MindWaveDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *MindWaveDriver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *MindWaveDriver) parse(buf *bytes.Buffer) error { _ = "STUB: not implemented"; return nil }

func (d *MindWaveDriver) parsePacket(buf *bytes.Buffer) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *MindWaveDriver) parseEEG(data []byte) MindWaveEEGData {
	_ = "STUB: not implemented"
	return *new(MindWaveEEGData)
}

func (d *MindWaveDriver) parse3ByteInteger(data []byte) int { _ = "STUB: not implemented"; return 0 }

func (d *MindWaveDriver) adaptor() mindWaveSerialAdaptor {
	_ = "STUB: not implemented"
	return *new(mindWaveSerialAdaptor)
}
