package adaptors

type AnalogPinsOptionApplier interface {
	apply(cfg *analogPinsConfiguration)
}

type analogPinsDebugOption bool

func (o analogPinsDebugOption) String() string { _ = "STUB: not implemented"; return "" }

func (o analogPinsDebugOption) apply(cfg *analogPinsConfiguration) {
	_ = "STUB: not implemented"
	return
}
