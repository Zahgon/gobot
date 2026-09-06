package spherocommon

const (
	ErrorEvent = "error"

	SensorDataEvent = "sensordata"

	CollisionEvent = "collision"
)

func DefaultDataStreamingConfig() DataStreamingConfig {
	_ = "STUB: not implemented"
	return *new(DataStreamingConfig)
}

func CalculateChecksum(buf []byte) byte { _ = "STUB: not implemented"; return 0 }

//nolint:gosec // TODO: fix later
