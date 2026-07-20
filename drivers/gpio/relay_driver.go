package gpio

type relayOptionApplier interface {
	apply(cfg *relayConfiguration)
}

type relayConfiguration struct {
	inverted bool
}

type relayInvertedOption bool

type RelayDriver struct {
	*driver

	relayCfg *relayConfiguration
	high     bool
}

func NewRelayDriver(a DigitalWriter, pin string, opts ...interface{}) *RelayDriver {
	_ = "STUB: not implemented"
	//nolint:forcetypeassert // no error return value, so there is no better way
	return nil
}

func WithRelayInverted() relayOptionApplier {
	_ = "STUB: not implemented"
	return *new(relayOptionApplier)
}

func (d *RelayDriver) State() bool { _ = "STUB: not implemented"; return false }

func (d *RelayDriver) On() error { _ = "STUB: not implemented"; return nil }

func (d *RelayDriver) Off() error { _ = "STUB: not implemented"; return nil }

func (d *RelayDriver) Toggle() error { _ = "STUB: not implemented"; return nil }

func (d *RelayDriver) IsInverted() bool { _ = "STUB: not implemented"; return false }

func (o relayInvertedOption) String() string { _ = "STUB: not implemented"; return "" }

func (o relayInvertedOption) apply(cfg *relayConfiguration) { _ = "STUB: not implemented"; return }
