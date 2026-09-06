//go:build gocv
// +build gocv

package opencv

import (
	"gobot.io/x/gobot/v2"
	"gocv.io/x/gocv"
)

type window interface {
	IMShow(gocv.Mat)
}

type WindowDriver struct {
	name   string
	window window
	start  func(*WindowDriver)
}

func NewWindowDriver() *WindowDriver { _ = "STUB: not implemented"; return nil }

func (w *WindowDriver) Name() string { _ = "STUB: not implemented"; return "" }

func (w *WindowDriver) SetName(n string) { _ = "STUB: not implemented"; return }

func (w *WindowDriver) Connection() gobot.Connection {
	_ = "STUB: not implemented"
	return *new(gobot.Connection)
}

func (w *WindowDriver) Start() error { _ = "STUB: not implemented"; return nil }

func (w *WindowDriver) Halt() error { _ = "STUB: not implemented"; return nil }

func (w *WindowDriver) ShowImage(img gocv.Mat) { _ = "STUB: not implemented"; return }

func (w *WindowDriver) WaitKey(pause int) int { _ = "STUB: not implemented"; return 0 }
