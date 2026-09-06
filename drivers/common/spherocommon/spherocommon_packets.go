package spherocommon

type LocatorConfig struct {
	Flags uint8

	X int16

	Y int16

	YawTare int16
}

type CollisionConfig struct {
	Method uint8

	Xt uint8

	Yt uint8

	Xs uint8

	Ys uint8

	Dead uint8
}

type DataStreamingConfig struct {
	N uint16

	M uint16

	Mask uint32

	Pcnt uint8

	Mask2 uint32
}

type PowerStatePacket struct {
	RecVer uint8

	PowerState uint8

	BattVoltage uint16

	NumCharges uint16

	TimeSinceChg uint16
}

type CollisionPacket struct {
	X, Y, Z int16

	Axis byte

	XMagnitude, YMagnitude int16

	Speed uint8

	Timestamp uint32
}

type DataStreamingPacket struct {
	RawAccX int16

	RawAccY int16

	RawAccZ int16

	RawGyroX int16

	RawGyroY int16

	RawGyroZ int16

	Rsrv1 int16

	Rsrv2 int16

	Rsrv3 int16

	RawRMotorBack int16

	RawLMotorBack int16

	RawLMotor int16

	RawRMotor int16

	FiltPitch int16

	FiltRoll int16

	FiltYaw int16

	FiltAccX int16

	FiltAccY int16

	FiltAccZ int16

	FiltGyroX int16

	FiltGyroY int16

	FiltGyroZ int16

	Rsrv4 int16

	Rsrv5 int16

	Rsrv6 int16

	FiltRMotorBack int16

	FiltLMotorBack int16

	Rsrv7 int16

	Rsrv8 int16

	Rsrv9 int16

	Rsrv10 int16

	Rsrv11 int16

	Quat0 int16

	Quat1 int16

	Quat2 int16

	Quat3 int16

	OdomX int16

	OdomY int16

	AccelOne int16

	VeloX int16

	VeloY int16
}
