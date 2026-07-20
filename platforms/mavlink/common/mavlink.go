package mavlink

import (
	"io"
)

const (
	MAVLINK_BIG_ENDIAN     = 0
	MAVLINK_LITTLE_ENDIAN  = 1
	MAVLINK_10_STX         = 254
	MAVLINK_20_STX         = 253
	MAVLINK_ENDIAN         = MAVLINK_LITTLE_ENDIAN
	MAVLINK_ALIGNED_FIELDS = 1
	MAVLINK_CRC_EXTRA      = 1
	X25_INIT_CRC           = 0xffff
	X25_VALIDATE_CRC       = 0xf0b8
)

var sequence uint16 = 0

func generateSequence() uint8 { _ = "STUB: not implemented"; return 0 }

//nolint:gosec // ok here

type MAVLinkMessage interface {
	Id() uint8
	Len() uint8
	Crc() uint8
	Pack() []byte
	Decode(buf []byte)
}

type MAVLinkPacket struct {
	Protocol    uint8
	Length      uint8
	Sequence    uint8
	SystemID    uint8
	ComponentID uint8
	MessageID   uint8
	Data        []uint8
	Checksum    uint16
}

func ReadMAVLinkPacket(r io.Reader) (*MAVLinkPacket, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func CraftMAVLinkPacket(systemID uint8, cComponentID uint8, mMessage MAVLinkMessage) *MAVLinkPacket {
	_ = "STUB: not implemented"
	return nil
}

func NewMAVLinkPacket(
	pProtocol uint8,
	lLength uint8,
	sSequence uint8,
	sSystemID uint8,
	cComponentID uint8,
	mMessageID uint8,
	dData []uint8,
) *MAVLinkPacket {
	_ = "STUB: not implemented"
	return nil
}

func (m *MAVLinkPacket) MAVLinkMessage() (MAVLinkMessage, error) {
	_ = "STUB: not implemented"
	return *new(MAVLinkMessage), nil
}

func (m *MAVLinkPacket) Pack() []byte { _ = "STUB: not implemented"; return nil }

func (m *MAVLinkPacket) Decode(buf []byte) { _ = "STUB: not implemented"; return }

func read(r io.Reader, length int) ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func crcAccumulate(data uint8, crcAccum uint16) uint16 { _ = "STUB: not implemented"; return 0 }

//nolint:gosec // ok here

func crcInit() uint16 { _ = "STUB: not implemented"; return 0 }

func crcCalculate(m *MAVLinkPacket) uint16 { _ = "STUB: not implemented"; return 0 }
