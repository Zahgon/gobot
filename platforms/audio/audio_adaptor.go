package audio

import (
	"os/exec"
)

type Adaptor struct {
	name string
}

func NewAdaptor() *Adaptor { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Name() string { _ = "STUB: not implemented"; return "" }

func (a *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }

func (a *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (a *Adaptor) Sound(fileName string) []error { _ = "STUB: not implemented"; return nil }

func CommandName(fileName string) (string, error) { _ = "STUB: not implemented"; return "", nil }

var execCommand = exec.Command

func RunCommand(audioCommand string, filename string) error { _ = "STUB: not implemented"; return nil }
