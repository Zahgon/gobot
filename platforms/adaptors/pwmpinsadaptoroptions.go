package adaptors

import "time"

type PwmPinsOptionApplier interface {
	apply(cfg *pwmPinsConfiguration)
}

type pwmPinsDebugOption bool

type pwmPinsInitializeOption pwmPinInitializer

type pwmPinsUsePiBlasterPinOption bool

type pwmPinsPeriodDefaultOption uint32

type pwmPinsPeriodMinimumOption uint32

type pwmPinsDutyRateMinimumOption float64

type pwmPinsPolarityInvertedIdentifierOption string

type pwmPinsAdjustDutyOnSetPeriodOption bool

type pwmPinsDefaultPeriodForPinOption struct {
	id     string
	period uint32
}

type pwmPinsServoDutyScaleForPinOption struct {
	id  string
	min time.Duration
	max time.Duration
}

type pwmPinsServoAngleScaleForPinOption struct {
	id        string
	minDegree float64
	maxDegree float64
}

func (o pwmPinsDebugOption) String() string { _ = "STUB: not implemented"; return "" }

func (o pwmPinsInitializeOption) String() string { _ = "STUB: not implemented"; return "" }

func (o pwmPinsUsePiBlasterPinOption) String() string { _ = "STUB: not implemented"; return "" }

func (o pwmPinsPeriodDefaultOption) String() string { _ = "STUB: not implemented"; return "" }

func (o pwmPinsPeriodMinimumOption) String() string { _ = "STUB: not implemented"; return "" }

func (o pwmPinsDutyRateMinimumOption) String() string { _ = "STUB: not implemented"; return "" }

func (o pwmPinsPolarityInvertedIdentifierOption) String() string {
	_ = "STUB: not implemented"
	return ""
}

func (o pwmPinsAdjustDutyOnSetPeriodOption) String() string { _ = "STUB: not implemented"; return "" }

func (o pwmPinsDefaultPeriodForPinOption) String() string { _ = "STUB: not implemented"; return "" }

func (o pwmPinsServoDutyScaleForPinOption) String() string { _ = "STUB: not implemented"; return "" }

func (o pwmPinsServoAngleScaleForPinOption) String() string { _ = "STUB: not implemented"; return "" }

func (o pwmPinsDebugOption) apply(cfg *pwmPinsConfiguration) { _ = "STUB: not implemented"; return }

func (o pwmPinsInitializeOption) apply(cfg *pwmPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o pwmPinsUsePiBlasterPinOption) apply(cfg *pwmPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o pwmPinsPeriodDefaultOption) apply(cfg *pwmPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o pwmPinsPeriodMinimumOption) apply(cfg *pwmPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o pwmPinsDutyRateMinimumOption) apply(cfg *pwmPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o pwmPinsPolarityInvertedIdentifierOption) apply(cfg *pwmPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o pwmPinsAdjustDutyOnSetPeriodOption) apply(cfg *pwmPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o pwmPinsDefaultPeriodForPinOption) apply(cfg *pwmPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o pwmPinsServoDutyScaleForPinOption) apply(cfg *pwmPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}

func (o pwmPinsServoAngleScaleForPinOption) apply(cfg *pwmPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}
