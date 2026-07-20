package gpio

import (
	"sync"
	"time"
)

const (
	stepperDriverDebug = false

	StepperDriverForward = "forward"

	StepperDriverBackward = "backward"
)

type phase [][4]byte

var StepperModes = struct {
	SinglePhaseStepping phase
	DualPhaseStepping   phase
	HalfStepping        phase
}{

	SinglePhaseStepping: phase{
		{1, 0, 0, 0},
		{0, 1, 0, 0},
		{0, 0, 1, 0},
		{0, 0, 0, 1},
	},

	DualPhaseStepping: phase{
		{1, 0, 0, 1},
		{1, 1, 0, 0},
		{0, 1, 1, 0},
		{0, 0, 1, 1},
	},

	HalfStepping: phase{
		{1, 0, 0, 1},
		{1, 0, 0, 0},
		{1, 1, 0, 0},
		{0, 1, 0, 0},
		{0, 1, 1, 0},
		{0, 0, 1, 0},
		{0, 0, 1, 1},
		{0, 0, 0, 1},
	},
}

type StepperDriver struct {
	*driver

	pins        [4]string
	phase       phase
	stepsPerRev float32

	stepperDebug   bool
	speedRpm       uint
	direction      string
	skipStepErrors bool
	haltIfRunning  bool
	disabled       bool
	valueMutex     *sync.Mutex

	stepFunc          func() error
	sleepFunc         func() error
	stepNum           int
	stopAsynchRunFunc func(bool) error
}

func NewStepperDriver(
	a DigitalWriter,
	pins [4]string,
	phase phase,
	stepsPerRev uint,
	opts ...interface{},
) *StepperDriver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // no error return value, so there is no better way

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

func (d *StepperDriver) Move(stepsToMove int) error { _ = "STUB: not implemented"; return nil }

func (d *StepperDriver) MoveDeg(degs int) error { _ = "STUB: not implemented"; return nil }

func (d *StepperDriver) Run() error { _ = "STUB: not implemented"; return nil }

func (d *StepperDriver) IsMoving() bool { _ = "STUB: not implemented"; return false }

func (d *StepperDriver) Stop() error { _ = "STUB: not implemented"; return nil }

func (d *StepperDriver) Sleep() error { _ = "STUB: not implemented"; return nil }

func (d *StepperDriver) SetDirection(direction string) error { _ = "STUB: not implemented"; return nil }

func (d *StepperDriver) MaxSpeed() uint { _ = "STUB: not implemented"; return 0 }

func (d *StepperDriver) SetSpeed(rpm uint) error { _ = "STUB: not implemented"; return nil }

func (d *StepperDriver) CurrentStep() int { _ = "STUB: not implemented"; return 0 }

func (d *StepperDriver) SetHaltIfRunning(val bool) { _ = "STUB: not implemented"; return }

func (d *StepperDriver) shutdown() error { _ = "STUB: not implemented"; return nil }

func (d *StepperDriver) stepAsynch(stepsToMove float64) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // TODO: fix later

func (d *StepperDriver) getDelayPerStep() time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

func (d *StepperDriver) phasedStepping() error { _ = "STUB: not implemented"; return nil }

func (d *StepperDriver) sleepOuputs() error { _ = "STUB: not implemented"; return nil }

func (d *StepperDriver) stopIfRunning() error { _ = "STUB: not implemented"; return nil }

func (d *StepperDriver) debug(text string) { _ = "STUB: not implemented"; return }
