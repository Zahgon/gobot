package system

import (
	"sync"
	"unsafe"
)

const (
	i2cDeviceDebug  = false
	forceSetAddress = false
)

const (
	I2C_TARGET = 0x0703
	I2C_FUNCS  = 0x0705
	I2C_SMBUS  = 0x0720

	I2C_SMBUS_READ  = 1
	I2C_SMBUS_WRITE = 0

	I2C_FUNC_SMBUS_READ_BYTE        = 0x00020000
	I2C_FUNC_SMBUS_WRITE_BYTE       = 0x00040000
	I2C_FUNC_SMBUS_READ_BYTE_DATA   = 0x00080000
	I2C_FUNC_SMBUS_WRITE_BYTE_DATA  = 0x00100000
	I2C_FUNC_SMBUS_READ_WORD_DATA   = 0x00200000
	I2C_FUNC_SMBUS_WRITE_WORD_DATA  = 0x00400000
	I2C_FUNC_SMBUS_READ_BLOCK_DATA  = 0x01000000
	I2C_FUNC_SMBUS_WRITE_BLOCK_DATA = 0x02000000
	I2C_FUNC_SMBUS_READ_I2C_BLOCK   = 0x04000000
	I2C_FUNC_SMBUS_WRITE_I2C_BLOCK  = 0x08000000

	I2C_SMBUS_BYTE             = 1
	I2C_SMBUS_BYTE_DATA        = 2
	I2C_SMBUS_WORD_DATA        = 3
	I2C_SMBUS_PROC_CALL        = 4
	I2C_SMBUS_BLOCK_DATA       = 5
	I2C_SMBUS_I2C_BLOCK_BROKEN = 6
	I2C_SMBUS_BLOCK_PROC_CALL  = 7
	I2C_SMBUS_I2C_BLOCK_DATA   = 8
)

type i2cSmbusIoctlData struct {
	readWrite byte
	command   byte
	protocol  uint32
	data      unsafe.Pointer
}

type i2cDevice struct {
	location    string
	sys         systemCaller
	fs          filesystem
	file        File
	funcs       uint64
	lastAddress int
	mutex       sync.Mutex
}

func (a *Accesser) NewI2cDevice(location string) (*i2cDevice, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *i2cDevice) Close() error { _ = "STUB: not implemented"; return nil }

func (d *i2cDevice) ReadByte(address int) (byte, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *i2cDevice) ReadByteData(address int, reg uint8) (uint8, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *i2cDevice) ReadWordData(address int, reg uint8) (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *i2cDevice) ReadBlockData(address int, reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *i2cDevice) WriteByte(address int, val byte) error { _ = "STUB: not implemented"; return nil }

func (d *i2cDevice) WriteByteData(address int, reg uint8, val uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *i2cDevice) WriteWordData(address int, reg uint8, val uint16) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *i2cDevice) WriteBlockData(address int, reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *i2cDevice) WriteBytes(address int, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *i2cDevice) Read(address int, b []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *i2cDevice) Write(address int, b []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *i2cDevice) readBlockDataFallback(address int, reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *i2cDevice) writeBlockDataFallback(address int, reg uint8, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *i2cDevice) writeBytes(address int, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *i2cDevice) write(address int, b []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *i2cDevice) readAndCheckCount(address int, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *i2cDevice) read(address int, b []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *i2cDevice) queryFunctionality(requested uint64, sender string) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *i2cDevice) smbusAccess(
	address int,
	readWrite byte,
	command byte,
	protocol uint32,
	dataStart unsafe.Pointer,
) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *i2cDevice) setAddress(address int) error { _ = "STUB: not implemented"; return nil }

func (d *i2cDevice) syscallIoctl(signal uintptr, payload unsafe.Pointer, address int, sender string) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:gosec // TODO: fix later

func (d *i2cDevice) openFileLazy(sender string) error {
	_ = "STUB: not implemented" //nolint:unparam // useful for debugging
	return nil
}
