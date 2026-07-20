package i2c

import (
	"sync"
)

const adafruit2348Debug = false

const (
	adafruit2348MotorHatDefaultAddress = 0x60
	adafruit2348StepperMicrosteps      = 8
)

type Adafruit2348Direction int

type Adafruit2348StepStyle int

const (
	Adafruit2348Forward Adafruit2348Direction = iota
	Adafruit2348Backward
	Adafruit2348Release
)

const (
	Adafruit2348Single Adafruit2348StepStyle = iota
	Adafruit2348Double
	Adafruit2348Interleave
	Adafruit2348Microstep
)

type adafruit2348DCMotor struct {
	pwmPin, in1Pin, in2Pin byte
}

type adafruit2348StepperMotor struct {
	pwmPinA, pwmPinB      byte
	ain1, ain2            byte
	bin1, bin2            byte
	secPerStep            float64
	currentStep, revSteps int
}

type Adafruit2348Driver struct {
	*PCA9685Driver

	dcMotors              []adafruit2348DCMotor
	stepperMotors         []adafruit2348StepperMotor
	stepperMicrostepCurve []int
	step2coils            map[int][]int32
	stepperSpeedMutex     *sync.Mutex
}

func NewAdafruit2348Driver(c Connector, options ...func(Config)) *Adafruit2348Driver {
	_ = "STUB: not implemented"
	return nil
}

func (d *Adafruit2348Driver) SetDCMotorSpeed(dcMotor int, speed int32) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // TODO: fix later

func (d *Adafruit2348Driver) RunDCMotor(dcMotor int, dir Adafruit2348Direction) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Adafruit2348Driver) SetStepperMotorSpeed(stepperMotor int, rpm int) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Adafruit2348Driver) Step(motor, steps int, dir Adafruit2348Direction, style Adafruit2348StepStyle) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Adafruit2348Driver) oneStep(motor int, dir Adafruit2348Direction, style Adafruit2348StepStyle) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

//nolint:gosec // TODO: fix later

//nolint:gosec // TODO: fix later

func (d *Adafruit2348Driver) setPin(pin byte, value int32) error {
	_ = "STUB: not implemented"
	return nil
}
