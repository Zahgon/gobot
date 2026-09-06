package gobot

type Event struct {
	Name string
	Data interface{}
}

func NewEvent(name string, data interface{}) *Event { _ = "STUB: not implemented"; return nil }
