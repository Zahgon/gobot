package gobot

type Driver interface {
	Name() string

	SetName(s string)

	Start() error

	Halt() error

	Connection() Connection
}

type Pinner interface {
	Pin() string
}
