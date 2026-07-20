package sphero

import (
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/common/spherocommon"
	"gobot.io/x/gobot/v2/drivers/serial"
)

type spheroSerialAdaptor interface {
	gobot.Adaptor
	serial.SerialReader
	serial.SerialWriter

	IsConnected() bool
}

type packet struct {
	header   []uint8
	body     []uint8
	checksum uint8
}

type SpheroDriver struct {
	*serial.Driver
	gobot.Eventer

	seq              uint8
	asyncResponse    [][]uint8
	syncResponse     [][]uint8
	packetChannel    chan *packet
	responseChannel  chan []uint8
	originalColor    []uint8
	shutdownWaitTime time.Duration
}

func NewSpheroDriver(a spheroSerialAdaptor, opts ...serial.OptionApplier) *SpheroDriver {
	_ = "STUB: not implemented"
	return nil
}

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

//nolint:forcetypeassert // ok here

func (d *SpheroDriver) SetRGB(r uint8, g uint8, b uint8) { _ = "STUB: not implemented"; return }

func (d *SpheroDriver) GetRGB() []uint8 { _ = "STUB: not implemented"; return nil }

func (d *SpheroDriver) ReadLocator() []int16 { _ = "STUB: not implemented"; return nil }

func (d *SpheroDriver) SetBackLED(level uint8) { _ = "STUB: not implemented"; return }

func (d *SpheroDriver) SetRotationRate(level uint8) { _ = "STUB: not implemented"; return }

func (d *SpheroDriver) SetHeading(heading uint16) {
	_ = "STUB: not implemented"
	//nolint:gosec // TODO: fix later
	return
}

func (d *SpheroDriver) SetStabilization(on bool) { _ = "STUB: not implemented"; return }

func (d *SpheroDriver) Roll(speed uint8, heading uint16) {
	_ = "STUB: not implemented"
	//nolint:gosec // TODO: fix later
	return
}

func (d *SpheroDriver) ConfigureLocator(lc spherocommon.LocatorConfig) {
	_ = "STUB: not implemented"
	return
}

func (d *SpheroDriver) SetDataStreaming(dsc spherocommon.DataStreamingConfig) {
	_ = "STUB: not implemented"
	return
}

func (d *SpheroDriver) Stop() { _ = "STUB: not implemented"; return }

func (d *SpheroDriver) ConfigureCollisionDetection(cc spherocommon.CollisionConfig) {
	_ = "STUB: not implemented"
	return
}

func (d *SpheroDriver) StartCalibration() { _ = "STUB: not implemented"; return }

func (d *SpheroDriver) FinishCalibration() { _ = "STUB: not implemented"; return }

func (d *SpheroDriver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *SpheroDriver) shutdown() error { _ = "STUB: not implemented"; return nil }

func (d *SpheroDriver) enableStopOnDisconnect() { _ = "STUB: not implemented"; return }

func (d *SpheroDriver) handleCollisionDetected(data []uint8) { _ = "STUB: not implemented"; return }

func (d *SpheroDriver) handleDataStreaming(data []uint8) { _ = "STUB: not implemented"; return }

func (d *SpheroDriver) getSyncResponse(packet *packet) []byte {
	_ = "STUB: not implemented"
	return nil
}

func (d *SpheroDriver) sendCraftPacket(body []uint8, cid byte) { _ = "STUB: not implemented"; return }

func (d *SpheroDriver) craftPacket(body []uint8, cid byte) *packet {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // TODO: fix later

func (d *SpheroDriver) write(packet *packet) error { _ = "STUB: not implemented"; return nil }

func (d *SpheroDriver) readHeader() []uint8 { _ = "STUB: not implemented"; return nil }

func (d *SpheroDriver) readBody(length uint8) []uint8 { _ = "STUB: not implemented"; return nil }

func (d *SpheroDriver) readNextChunk(length int) []uint8 { _ = "STUB: not implemented"; return nil }

func (d *SpheroDriver) adaptor() spheroSerialAdaptor {
	_ = "STUB: not implemented"
	return *new(spheroSerialAdaptor)
}

func spheroDefaultCollisionConfig() spherocommon.CollisionConfig {
	_ = "STUB: not implemented"
	return *new(spherocommon.CollisionConfig)
}

func spheroDefaultLocatorConfig() spherocommon.LocatorConfig {
	_ = "STUB: not implemented"
	return *new(spherocommon.LocatorConfig)
}
