package i2c

const pcf8591DefaultAddress = 0x48

const (
	pcf8591Debug = false
)

type (
	pcf8591Mode    uint8
	PCF8591Channel uint8
)

const (
	pcf8591_CHAN0 PCF8591Channel = 0x00
	pcf8591_CHAN1 PCF8591Channel = 0x01
	pcf8591_CHAN2 PCF8591Channel = 0x02
	pcf8591_CHAN3 PCF8591Channel = 0x03
)

const pcf8591_AION = 0x04

const (
	pcf8591_ALLSINGLE pcf8591Mode = 0x00
	pcf8591_THREEDIFF pcf8591Mode = 0x10
	pcf8591_MIXED     pcf8591Mode = 0x20
	pcf8591_TWODIFF   pcf8591Mode = 0x30
	pcf8591_ANAON     pcf8591Mode = 0x40
)

const pcf8591_ADMASK = 0x33

type pcf8591ModeChan struct {
	mode    pcf8591Mode
	channel PCF8591Channel
}

var pcf8591ModeMap = map[string]pcf8591ModeChan{
	"s.0":   {pcf8591_ALLSINGLE, pcf8591_CHAN0},
	"0":     {pcf8591_ALLSINGLE, pcf8591_CHAN0},
	"s.1":   {pcf8591_ALLSINGLE, pcf8591_CHAN1},
	"1":     {pcf8591_ALLSINGLE, pcf8591_CHAN1},
	"s.2":   {pcf8591_ALLSINGLE, pcf8591_CHAN2},
	"2":     {pcf8591_ALLSINGLE, pcf8591_CHAN2},
	"s.3":   {pcf8591_ALLSINGLE, pcf8591_CHAN3},
	"3":     {pcf8591_ALLSINGLE, pcf8591_CHAN3},
	"d.0-1": {pcf8591_TWODIFF, pcf8591_CHAN0},
	"0-1":   {pcf8591_TWODIFF, pcf8591_CHAN0},
	"d.2-3": {pcf8591_TWODIFF, pcf8591_CHAN1},
	"m.0":   {pcf8591_MIXED, pcf8591_CHAN0},
	"m.1":   {pcf8591_MIXED, pcf8591_CHAN1},
	"m.2-3": {pcf8591_MIXED, pcf8591_CHAN2},
	"t.0-3": {pcf8591_THREEDIFF, pcf8591_CHAN0},
	"0-3":   {pcf8591_THREEDIFF, pcf8591_CHAN0},
	"t.1-3": {pcf8591_THREEDIFF, pcf8591_CHAN1},
	"1-3":   {pcf8591_THREEDIFF, pcf8591_CHAN1},
	"t.2-3": {pcf8591_THREEDIFF, pcf8591_CHAN2},
}

type PCF8591Driver struct {
	*Driver

	lastCtrlByte        byte
	lastAnaOut          byte
	additionalReadWrite uint8
	additionalRead      uint8
	forceRefresh        bool
	LastRead            [][]byte
}

func NewPCF8591Driver(c Connector, options ...func(Config)) *PCF8591Driver {
	_ = "STUB: not implemented"
	return nil
}

func WithPCF8591With400kbitStabilization(additionalReadWrite, additionalRead int) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // checked before
//nolint:gosec // checked before

func WithPCF8591ForceRefresh(val uint8) func(Config) { _ = "STUB: not implemented"; return nil }

func (d *PCF8591Driver) AnalogRead(description string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *PCF8591Driver) AnalogWrite(pin string, value int) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCF8591Driver) AnalogOutputState(state bool) error { _ = "STUB: not implemented"; return nil }

func PCF8591ParseModeChan(description string) (*pcf8591ModeChan, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *PCF8591Driver) writeCtrlByte(ctrlByte uint8, forceRefresh bool) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCF8591Driver) readBuf(nr uint8, cntBytes uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (mc pcf8591ModeChan) pcf8591IsDiff() bool { _ = "STUB: not implemented"; return false }

func (d *PCF8591Driver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *PCF8591Driver) shutdown() error { _ = "STUB: not implemented"; return nil }

func (d *PCF8591Driver) analogOutputState(state bool) error { _ = "STUB: not implemented"; return nil }
