//go:build libusb
// +build libusb

package digispark

//#cgo pkg-config: libusb
//#include "littleWire.h"
//#include "littleWire_servo.h"
// typedef usb_dev_handle littleWire;
import "C"

type lw interface {
	digitalWrite(pin uint8, state uint8) error
	pinMode(pin uint8, mode uint8) error
	pwmInit() error
	pwmStop() error
	pwmUpdateCompare(channelA uint8, channelb uint8) error
	pwmUpdatePrescaler(value uint) error
	servoInit() error
	servoUpdateLocation(locationA uint8, locationB uint8) error
	i2cInit() error
	i2cStart(address7bit uint8, direction uint8) error
	i2cWrite(sendBuffer []byte, length int, endWithStop uint8) error
	i2cRead(readBuffer []byte, length int, endWithStop uint8) error
	i2cUpdateDelay(duration uint) error
	error() error
}

type littleWire struct {
	lwHandle *C.littleWire
}

func littleWireConnect() *littleWire { _ = "STUB: not implemented"; return nil }

func (l *littleWire) digitalWrite(pin uint8, state uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (l *littleWire) pinMode(pin uint8, mode uint8) error { _ = "STUB: not implemented"; return nil }

func (l *littleWire) pwmInit() error { _ = "STUB: not implemented"; return nil }

func (l *littleWire) pwmStop() error { _ = "STUB: not implemented"; return nil }

func (l *littleWire) pwmUpdateCompare(channelA uint8, channelB uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (l *littleWire) pwmUpdatePrescaler(value uint) error { _ = "STUB: not implemented"; return nil }

func (l *littleWire) servoInit() error { _ = "STUB: not implemented"; return nil }

func (l *littleWire) servoUpdateLocation(locationA uint8, locationB uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (l *littleWire) i2cInit() error { _ = "STUB: not implemented"; return nil }

func (l *littleWire) i2cStart(address7bit uint8, direction uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (l *littleWire) i2cWrite(sendBuffer []byte, length int, endWithStop uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (l *littleWire) i2cRead(readBuffer []byte, length int, endWithStop uint8) error {
	_ = "STUB: not implemented"
	return nil
}

func (l *littleWire) i2cUpdateDelay(duration uint) error { _ = "STUB: not implemented"; return nil }

func (l *littleWire) error() error { _ = "STUB: not implemented"; return nil }
