package i2c

import (
	"time"
)

const (
	pcf8583Debug = false

	pcf8583DefaultAddress = 0x50

	pcf8583RamOffset = 0x10
)

type PCF8583Control uint8

const (
	pcf8583Reg_CTRL = iota
	pcf8583Reg_SUBSEC_D0D1
	pcf8583Reg_SEC_D2D3
	pcf8583Reg_MIN_D4D5
	pcf8583Reg_HOUR
	pcf8583Reg_YEARDATE
	pcf8583Reg_WEEKDAYMONTH
	pcf8583Reg_TIMER
	pcf8583Reg_ALARMCTRL

	pcf8583CtrlTimerFlag     PCF8583Control = 0x01
	pcf8583CtrlAlarmFlag     PCF8583Control = 0x02
	pcf8583CtrlAlarmEnable   PCF8583Control = 0x04
	pcf8583CtrlMask          PCF8583Control = 0x08
	PCF8583CtrlModeClock50   PCF8583Control = 0x10
	PCF8583CtrlModeCounter   PCF8583Control = 0x20
	PCF8583CtrlModeTest      PCF8583Control = 0x30
	pcf8583CtrlHoldLastCount PCF8583Control = 0x40
	pcf8583CtrlStopCounting  PCF8583Control = 0x80
)

type PCF8583Driver struct {
	*Driver

	mode       PCF8583Control
	yearOffset int
	ramOffset  byte
}

func NewPCF8583Driver(c Connector, options ...func(Config)) *PCF8583Driver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

func WithPCF8583Mode(mode PCF8583Control) func(Config) { _ = "STUB: not implemented"; return nil }

func (d *PCF8583Driver) WriteTime(val time.Time) error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later
//nolint:gosec // TODO: fix later
//nolint:gosec // TODO: fix later
//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

func (d *PCF8583Driver) ReadTime() (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

func (d *PCF8583Driver) WriteCounter(val int32) error { _ = "STUB: not implemented"; return nil }

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

func (d *PCF8583Driver) ReadCounter() (int32, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *PCF8583Driver) WriteRAM(address uint8, val uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *PCF8583Driver) ReadRAM(address uint8) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *PCF8583Driver) run(ctrlRegVal uint8) error { _ = "STUB: not implemented"; return nil }

func (d *PCF8583Driver) initialize() error { _ = "STUB: not implemented"; return nil }

func (c PCF8583Control) isClockMode() bool { _ = "STUB: not implemented"; return false }

func (c PCF8583Control) isCounterMode() bool { _ = "STUB: not implemented"; return false }

func (c PCF8583Control) isModeDiffer(mode PCF8583Control) bool {
	_ = "STUB: not implemented"
	return false
}

func pcf8583encodeBcd(val byte) byte { _ = "STUB: not implemented"; return 0 }

func pcf8583decodeBcd(bcd byte) byte { _ = "STUB: not implemented"; return 0 }
