package serialport

type optionApplier interface {
	apply(cfg *configuration)
}

type nameOption string

type baudRateOption int

func (o nameOption) String() string { _ = "STUB: not implemented"; return "" }

func (o baudRateOption) String() string { _ = "STUB: not implemented"; return "" }

func (o nameOption) apply(cfg *configuration) { _ = "STUB: not implemented"; return }

func (o baudRateOption) apply(cfg *configuration) { _ = "STUB: not implemented"; return }
