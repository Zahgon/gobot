package i2c

const (
	mpu6050Debug                = false
	mpu6050DefaultAddress       = 0x68
	mpu6050EarthStandardGravity = 9.80665
)

type (
	MPU6050DlpfConfig      uint8
	MPU6050FrameSyncConfig uint8
	MPU6050GyroFsConfig    uint8
	MPU6050AccelFsConfig   uint8
	MPU6050Pwr1ClockConfig uint8
)

const (
	mpu6050Reg_GeneralConfig   = 0x1A
	mpu6050Reg_GyroConfig      = 0x1B
	mpu6050Reg_AccelConfig     = 0x1C
	mpu6050Reg_AccelXoutH      = 0x3B
	mpu6050Reg_SignalPathReset = 0x68
	mpu6050Reg_PwrMgmt1        = 0x6B

	MPU6050General_Dlpf260Hz MPU6050DlpfConfig = 0x00
	MPU6050General_Dlpf184Hz MPU6050DlpfConfig = 0x01
	MPU6050General_Dlpf94Hz  MPU6050DlpfConfig = 0x02
	MPU6050General_Dlpf44Hz  MPU6050DlpfConfig = 0x03
	MPU6050General_Dlpf21Hz  MPU6050DlpfConfig = 0x04
	MPU6050General_Dlpf10Hz  MPU6050DlpfConfig = 0x05
	MPU6050General_Dlpf5Hz   MPU6050DlpfConfig = 0x06

	MPU6050General_FrameSyncDisabled MPU6050FrameSyncConfig = 0x00
	MPU6050General_FrameSyncTemp     MPU6050FrameSyncConfig = 0x01
	MPU6050General_FrameSyncGyroX    MPU6050FrameSyncConfig = 0x02
	MPU6050General_FrameSyncGyroY    MPU6050FrameSyncConfig = 0x03
	MPU6050General_FrameSyncGyroZ    MPU6050FrameSyncConfig = 0x04
	MPU6050General_FrameSyncAccelX   MPU6050FrameSyncConfig = 0x05
	MPU6050General_FrameSyncAccelY   MPU6050FrameSyncConfig = 0x06
	MPU6050General_FrameSyncAccelZ   MPU6050FrameSyncConfig = 0x07

	MPU6050Gyro_FsSel250dps  MPU6050GyroFsConfig = 0x00
	MPU6050Gyro_FsSel500dps  MPU6050GyroFsConfig = 0x01
	MPU6050Gyro_FsSel1000dps MPU6050GyroFsConfig = 0x02
	MPU6050Gyro_FsSel2000dps MPU6050GyroFsConfig = 0x03

	MPU6050Accel_AFsSel2g  MPU6050AccelFsConfig = 0x00
	MPU6050Accel_AFsSel4g  MPU6050AccelFsConfig = 0x01
	MPU6050Accel_AFsSel8g  MPU6050AccelFsConfig = 0x02
	MPU6050Accel_AFsSel16g MPU6050AccelFsConfig = 0x03

	mpu6050SignalReset_TempBit  = 0x01
	mpu6050SignalReset_AccelBit = 0x02
	mpu6050SignalReset_GyroBit  = 0x04

	MPU6050Pwr1_ClockIntern8G  MPU6050Pwr1ClockConfig = 0x00
	MPU6050Pwr1_ClockPllXGyro  MPU6050Pwr1ClockConfig = 0x01
	MPU6050Pwr1_ClockPllYGyro  MPU6050Pwr1ClockConfig = 0x02
	MPU6050Pwr1_ClockPllZGyro  MPU6050Pwr1ClockConfig = 0x03
	MPU6050Pwr1_ClockPllExt32K MPU6050Pwr1ClockConfig = 0x04
	MPU6050Pwr1_ClockPllExt19M MPU6050Pwr1ClockConfig = 0x05
	MPU6050Pwr1_ClockStop      MPU6050Pwr1ClockConfig = 0x07

	mpu6050Pwr1_SleepOnBit     = 0x40
	mpu6050Pwr1_DeviceResetBit = 0x80
)

type MPU6050ThreeDData struct {
	X float64
	Y float64
	Z float64
}

type MPU6050Driver struct {
	*Driver

	Accelerometer MPU6050ThreeDData
	Gyroscope     MPU6050ThreeDData
	Temperature   float64
	dlpf          MPU6050DlpfConfig
	frameSync     MPU6050FrameSyncConfig
	accelFs       MPU6050AccelFsConfig
	gyroFs        MPU6050GyroFsConfig
	clock         MPU6050Pwr1ClockConfig
	gravity       float64
}

var mpu6050AccelGain = map[MPU6050AccelFsConfig]uint16{
	MPU6050Accel_AFsSel2g:  16384,
	MPU6050Accel_AFsSel4g:  8192,
	MPU6050Accel_AFsSel8g:  4096,
	MPU6050Accel_AFsSel16g: 2028,
}

var mpu6050GyroGain = map[MPU6050GyroFsConfig]float64{
	MPU6050Gyro_FsSel250dps:  131.0,
	MPU6050Gyro_FsSel500dps:  65.5,
	MPU6050Gyro_FsSel1000dps: 32.8,
	MPU6050Gyro_FsSel2000dps: 16.4,
}

func NewMPU6050Driver(a Connector, options ...func(Config)) *MPU6050Driver {
	_ = "STUB: not implemented"
	return nil
}

func WithMPU6050DigitalFilter(val MPU6050DlpfConfig) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithMPU6050FrameSync(val MPU6050FrameSyncConfig) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithMPU6050AccelFullScaleRange(val MPU6050AccelFsConfig) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithMPU6050GyroFullScaleRange(val MPU6050GyroFsConfig) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithMPU6050ClockSource(val MPU6050Pwr1ClockConfig) func(Config) {
	_ = "STUB: not implemented"
	return nil
}

func WithMPU6050Gravity(val float64) func(Config) { _ = "STUB: not implemented"; return nil }

func (d *MPU6050Driver) GetData() error { _ = "STUB: not implemented"; return nil }

func (d *MPU6050Driver) waitForReset() error { _ = "STUB: not implemented"; return nil }

func (d *MPU6050Driver) initialize() error { _ = "STUB: not implemented"; return nil }
