package adaptors

type OneWireBusOptionApplier interface {
	apply(cfg *oneWireBusConfiguration)
}

type oneWireBusDebugOption bool

func (o oneWireBusDebugOption) String() string { _ = "STUB: not implemented"; return "" }

func (o oneWireBusDebugOption) apply(cfg *oneWireBusConfiguration) {
	_ = "STUB: not implemented"
	return
}
