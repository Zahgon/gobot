package sphero

import (
	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/drivers/ble"
	"gobot.io/x/gobot/v2/drivers/common/spherocommon"
)

type MotorModes uint8

const (
	Off MotorModes = iota
	Forward
	Reverse
	Brake
	Ignore
)

const (
	wakeChara     = "22bb746f2bbf75542d6f726568705327"
	txPowerChara  = "22bb746f2bb275542d6f726568705327"
	antiDosChara  = "22bb746f2bbd75542d6f726568705327"
	commandsChara = "22bb746f2ba175542d6f726568705327"
	responseChara = "22bb746f2ba675542d6f726568705327"

	packetHeaderSize = 5

	responsePacketMaxSize = 20

	collisionDataSize = 17

	collisionResponseSize = packetHeaderSize + collisionDataSize
)

type packet struct {
	header   []uint8
	body     []uint8
	checksum uint8
}

type Point2D struct {
	X int16
	Y int16
}

type OllieDriver struct {
	*ble.Driver
	gobot.Eventer

	defaultCollisionConfig spherocommon.CollisionConfig
	seq                    uint8
	collisionResponse      []uint8
	packetChannel          chan *packet
	asyncBuffer            []byte
	asyncMessage           []byte
	locatorCallback        func(p Point2D)
	powerstateCallback     func(p spherocommon.PowerStatePacket)
}

func NewOllieDriver(a gobot.BLEConnector, opts ...ble.OptionApplier) *OllieDriver {
	_ = "STUB: not implemented"
	return nil
}

func newOllieBaseDriver(
	a gobot.BLEConnector, name string,
	dcc spherocommon.CollisionConfig, opts ...ble.OptionApplier,
) *OllieDriver {
	_ = "STUB: not implemented"
	return nil
}

func (d *OllieDriver) SetTXPower(level int) error { _ = "STUB: not implemented"; return nil }

func (d *OllieDriver) Wake() error { _ = "STUB: not implemented"; return nil }

func (d *OllieDriver) ConfigureCollisionDetection(cc spherocommon.CollisionConfig) {
	_ = "STUB: not implemented"
	return
}

func (d *OllieDriver) GetLocatorData(f func(p Point2D)) { _ = "STUB: not implemented"; return }

func (d *OllieDriver) GetPowerState(f func(p spherocommon.PowerStatePacket)) {
	_ = "STUB: not implemented"
	return
}

func (d *OllieDriver) SetRGB(r uint8, g uint8, b uint8) { _ = "STUB: not implemented"; return }

func (d *OllieDriver) Roll(speed uint8, heading uint16) {
	_ = "STUB: not implemented"
	//nolint:gosec // TODO: fix later
	return
}

func (d *OllieDriver) Boost(state bool) { _ = "STUB: not implemented"; return }

func (d *OllieDriver) SetStabilization(state bool) { _ = "STUB: not implemented"; return }

func (d *OllieDriver) SetRotationRate(speed uint8) { _ = "STUB: not implemented"; return }

func (d *OllieDriver) SetRawMotorValues(lmode MotorModes, lpower uint8, rmode MotorModes, rpower uint8) {
	_ = "STUB: not implemented"
	return
}

func (d *OllieDriver) SetBackLEDBrightness(value uint8) { _ = "STUB: not implemented"; return }

func (d *OllieDriver) Stop() { _ = "STUB: not implemented"; return }

func (d *OllieDriver) Sleep() { _ = "STUB: not implemented"; return }

func (d *OllieDriver) SetDataStreamingConfig(dsc spherocommon.DataStreamingConfig) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *OllieDriver) initialize() error { _ = "STUB: not implemented"; return nil }

func (d *OllieDriver) antiDOSOff() error { _ = "STUB: not implemented"; return nil }

func (d *OllieDriver) writeCommand(packet *packet) error { _ = "STUB: not implemented"; return nil }

func (d *OllieDriver) enableStopOnDisconnect() { _ = "STUB: not implemented"; return }

func (d *OllieDriver) shutdown() error { _ = "STUB: not implemented"; return nil }

func (d *OllieDriver) handleResponses(data []byte) { _ = "STUB: not implemented"; return }

func (d *OllieDriver) handleDataStreaming(data []byte) { _ = "STUB: not implemented"; return }

func (d *OllieDriver) handleLocatorDetected(data []uint8) { _ = "STUB: not implemented"; return }

//nolint:gosec // ok here

//nolint:gosec // ok here

func (d *OllieDriver) handlePowerStateDetected(data []uint8) { _ = "STUB: not implemented"; return }

func (d *OllieDriver) handleCollisionDetected(data []uint8) { _ = "STUB: not implemented"; return }

func (d *OllieDriver) sendCraftPacket(body []uint8, did byte, cid byte) {
	_ = "STUB: not implemented"
	return
}

func (d *OllieDriver) craftPacket(body []uint8, did byte, cid byte) *packet {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // TODO: fix later

func ollieDefaultCollisionConfig() spherocommon.CollisionConfig {
	_ = "STUB: not implemented"
	return *new(spherocommon.CollisionConfig)
}
