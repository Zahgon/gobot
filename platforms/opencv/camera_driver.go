//go:build gocv
// +build gocv

package opencv

import (
	"gobot.io/x/gobot/v2"
	"gocv.io/x/gocv"
)

type capture interface {
	Read(img *gocv.Mat) bool
}

const (
	Frame = "frame"
)

type CameraDriver struct {
	gobot.Eventer
	name   string
	camera capture
	Source interface{}
	start  func(*CameraDriver) error
}

func NewCameraDriver(source interface{}) *CameraDriver { _ = "STUB: not implemented"; return nil }

func (c *CameraDriver) Name() string { _ = "STUB: not implemented"; return "" }

func (c *CameraDriver) SetName(n string) { _ = "STUB: not implemented"; return }

func (c *CameraDriver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (c *CameraDriver) Start() error { _ = "STUB: not implemented"; return nil }

func (c *CameraDriver) Halt() error { _ = "STUB: not implemented"; return nil }
