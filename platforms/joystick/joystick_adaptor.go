package joystick

import (
	js "github.com/0xcafed00d/joystick"
)

type Adaptor struct {
	name     string
	id       string
	joystick js.Joystick
	connect  func(*Adaptor) error
}

func NewAdaptor(id string) *Adaptor { _ = "STUB: not implemented"; return nil }

func (j *Adaptor) Name() string { _ = "STUB: not implemented"; return "" }

func (j *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }

func (j *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (j *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }
