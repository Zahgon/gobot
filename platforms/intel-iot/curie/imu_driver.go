package curie

import (
	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/platforms/firmata"
)

const (
	CURIE_IMU              = 0x11
	CURIE_IMU_READ_ACCEL   = 0x00
	CURIE_IMU_READ_GYRO    = 0x01
	CURIE_IMU_READ_TEMP    = 0x02
	CURIE_IMU_SHOCK_DETECT = 0x03
	CURIE_IMU_STEP_COUNTER = 0x04
	CURIE_IMU_TAP_DETECT   = 0x05
	CURIE_IMU_READ_MOTION  = 0x06
)

type AccelerometerData struct {
	X int16
	Y int16
	Z int16
}

type GyroscopeData struct {
	X int16
	Y int16
	Z int16
}

type ShockData struct {
	Axis      byte
	Direction byte
}

type TapData struct {
	Axis      byte
	Direction byte
}

type MotionData struct {
	AX int16
	AY int16
	AZ int16
	GX int16
	GY int16
	GZ int16
}

type IMUDriver struct {
	gobot.Eventer

	name       string
	connection *firmata.Adaptor
}

func NewIMUDriver(a *firmata.Adaptor) *IMUDriver { _ = "STUB: not implemented"; return nil }

func (imu *IMUDriver) Start() error { _ = "STUB: not implemented"; return nil }

//nolint:forcetypeassert // ok here

func (imu *IMUDriver) Halt() error { _ = "STUB: not implemented"; return nil }

func (imu *IMUDriver) Name() string { _ = "STUB: not implemented"; return "" }

func (imu *IMUDriver) SetName(n string) { _ = "STUB: not implemented"; return }

func (imu *IMUDriver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (imu *IMUDriver) ReadAccelerometer() error { _ = "STUB: not implemented"; return nil }

func (imu *IMUDriver) ReadGyroscope() error { _ = "STUB: not implemented"; return nil }

func (imu *IMUDriver) ReadTemperature() error { _ = "STUB: not implemented"; return nil }

func (imu *IMUDriver) EnableShockDetection(detect bool) error {
	_ = "STUB: not implemented"
	return nil
}

func (imu *IMUDriver) EnableStepCounter(count bool) error { _ = "STUB: not implemented"; return nil }

func (imu *IMUDriver) EnableTapDetection(detect bool) error { _ = "STUB: not implemented"; return nil }

func (imu *IMUDriver) ReadMotion() error { _ = "STUB: not implemented"; return nil }

func (imu *IMUDriver) handleEvent(data []byte) error { _ = "STUB: not implemented"; return nil }

func parseAccelerometerData(data []byte) (*AccelerometerData, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint:gosec // ok here
//nolint:gosec // ok here
//nolint:gosec // ok here

func parseGyroscopeData(data []byte) (*GyroscopeData, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint:gosec // ok here
//nolint:gosec // ok here
//nolint:gosec // ok here

func parseTemperatureData(data []byte) (float32, error) { _ = "STUB: not implemented"; return 0, nil }

//nolint:gosec // ok here
//nolint:gosec // ok here

func parseShockData(data []byte) (*ShockData, error) { _ = "STUB: not implemented"; return nil, nil }

func parseStepData(data []byte) (int16, error) { _ = "STUB: not implemented"; return 0, nil }

//nolint:gosec // ok here

func parseTapData(data []byte) (*TapData, error) { _ = "STUB: not implemented"; return nil, nil }

func parseMotionData(data []byte) (*MotionData, error) { _ = "STUB: not implemented"; return nil, nil }

//nolint:gosec // ok here
//nolint:gosec // ok here
//nolint:gosec // ok here

//nolint:gosec // ok here
//nolint:gosec // ok here
//nolint:gosec // ok here
