package testutil

type serialTestAdaptor struct {
	isConnected bool
	name        string

	simulateConnectErr bool
	simulateReadErr    bool
	simulateWriteErr   bool
}

func NewSerialTestAdaptor() *serialTestAdaptor { _ = "STUB: not implemented"; return nil }

func (t *serialTestAdaptor) SetSimulateConnectError(val bool) { _ = "STUB: not implemented"; return }

func (t *serialTestAdaptor) SetSimulateReadError(val bool) { _ = "STUB: not implemented"; return }

func (t *serialTestAdaptor) SetSimulateWriteError(val bool) { _ = "STUB: not implemented"; return }

func (t *serialTestAdaptor) IsConnected() bool { _ = "STUB: not implemented"; return false }

func (t *serialTestAdaptor) SerialRead(b []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (t *serialTestAdaptor) SerialWrite(b []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (t *serialTestAdaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (t *serialTestAdaptor) Finalize() error  { _ = "STUB: not implemented"; return nil }
func (t *serialTestAdaptor) Name() string     { _ = "STUB: not implemented"; return "" }
func (t *serialTestAdaptor) SetName(n string) { _ = "STUB: not implemented"; return }
