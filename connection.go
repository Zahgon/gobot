package gobot

type JSONConnection struct {
	Name    string `json:"name"`
	Adaptor string `json:"adaptor"`
}

func NewJSONConnection(connection Connection) *JSONConnection {
	_ = "STUB: not implemented"
	return nil
}

type Connection Adaptor

type Connections []Connection

func (c *Connections) Len() int { _ = "STUB: not implemented"; return 0 }

func (c *Connections) Each(f func(Connection)) { _ = "STUB: not implemented"; return }

func (c *Connections) Start() error { _ = "STUB: not implemented"; return nil }

func (c *Connections) Finalize() error { _ = "STUB: not implemented"; return nil }
