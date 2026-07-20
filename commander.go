package gobot

type commander struct {
	commands map[string]func(map[string]interface{}) interface{}
}

type Commander interface {
	Command(name string) (command func(map[string]interface{}) interface{})

	Commands() (commands map[string]func(map[string]interface{}) interface{})

	AddCommand(name string, command func(map[string]interface{}) interface{})
}

func NewCommander() Commander { _ = "STUB: not implemented"; return *new(Commander) }

func (c *commander) Command(name string) func(map[string]interface{}) interface{} {
	_ = "STUB: not implemented"
	return nil
}

func (c *commander) Commands() map[string]func(map[string]interface{}) interface{} {
	_ = "STUB: not implemented"
	return nil
}

func (c *commander) AddCommand(name string, command func(map[string]interface{}) interface{}) {
	_ = "STUB: not implemented"
	return
}
