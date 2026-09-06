package gobot

import (
	"os"
	"sync/atomic"
)

type JSONManager struct {
	Robots   []*JSONRobot `json:"robots"`
	Commands []string     `json:"commands"`
}

func NewJSONManager(gobot *Manager) *JSONManager { _ = "STUB: not implemented"; return nil }

type Manager struct {
	Commander
	Eventer

	robots  *Robots
	trap    func(chan os.Signal)
	AutoRun bool
	running atomic.Value
}

func NewManager() *Manager { _ = "STUB: not implemented"; return nil }

func (g *Manager) Start() error { _ = "STUB: not implemented"; return nil }

func (g *Manager) Stop() error { _ = "STUB: not implemented"; return nil }

func (g *Manager) Running() bool { _ = "STUB: not implemented"; return false }

//nolint:forcetypeassert // no error return value, so there is no better way

func (g *Manager) Robots() *Robots { _ = "STUB: not implemented"; return nil }

func (g *Manager) AddRobot(r *Robot) *Robot { _ = "STUB: not implemented"; return nil }

func (g *Manager) Robot(name string) *Robot { _ = "STUB: not implemented"; return nil }
