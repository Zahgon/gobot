package gobot

import "sync"

type eventChannel chan *Event

type eventer struct {
	eventnames map[string]string

	in eventChannel

	outs map[eventChannel]eventChannel

	eventsMutex sync.Mutex
}

const eventChanBufferSize = 10

type Eventer interface {
	Events() (eventnames map[string]string)

	Event(name string) string

	AddEvent(name string)

	DeleteEvent(name string)

	Publish(name string, data interface{})

	Subscribe() (events eventChannel)

	Unsubscribe(events eventChannel)

	On(name string, f func(s interface{})) error

	Once(name string, f func(s interface{})) error
}

func NewEventer() Eventer { _ = "STUB: not implemented"; return *new(Eventer) }

func (e *eventer) Events() map[string]string { _ = "STUB: not implemented"; return nil }

func (e *eventer) Event(name string) string { _ = "STUB: not implemented"; return "" }

func (e *eventer) AddEvent(name string) { _ = "STUB: not implemented"; return }

func (e *eventer) DeleteEvent(name string) { _ = "STUB: not implemented"; return }

func (e *eventer) Publish(name string, data interface{}) { _ = "STUB: not implemented"; return }

func (e *eventer) Subscribe() eventChannel { _ = "STUB: not implemented"; return *new(eventChannel) }

func (e *eventer) Unsubscribe(events eventChannel) { _ = "STUB: not implemented"; return }

func (e *eventer) On(n string, f func(s interface{})) error { _ = "STUB: not implemented"; return nil }

func (e *eventer) Once(n string, f func(s interface{})) error {
	_ = "STUB: not implemented"
	return nil
}
