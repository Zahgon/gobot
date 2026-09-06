package adaptors

type SpiBusOptionApplier interface {
	apply(cfg *spiBusConfiguration)
}

type spiBusDebugOption bool

type spiBusDigitalPinsForSystemSpiOption struct {
	sclkPin string
	ncsPin  string
	sdoPin  string
	sdiPin  string
}

func (o spiBusDebugOption) String() string { _ = "STUB: not implemented"; return "" }

func (o spiBusDigitalPinsForSystemSpiOption) String() string { _ = "STUB: not implemented"; return "" }

func (o spiBusDebugOption) apply(cfg *spiBusConfiguration) { _ = "STUB: not implemented"; return }

func (o spiBusDigitalPinsForSystemSpiOption) apply(cfg *spiBusConfiguration) {
	_ = "STUB: not implemented"
	return
}
