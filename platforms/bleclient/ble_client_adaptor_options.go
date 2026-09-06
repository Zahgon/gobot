package bleclient

import "time"

type optionApplier interface {
	apply(cfg *configuration)
}

type dropCharacteristicsOnDisconnect bool

type debugOption bool

type scanTimeoutOption time.Duration

type sleepAfterDisconnectOption time.Duration

func (o dropCharacteristicsOnDisconnect) String() string { _ = "STUB: not implemented"; return "" }

func (o debugOption) String() string { _ = "STUB: not implemented"; return "" }

func (o scanTimeoutOption) String() string { _ = "STUB: not implemented"; return "" }

func (o sleepAfterDisconnectOption) String() string { _ = "STUB: not implemented"; return "" }

func (o dropCharacteristicsOnDisconnect) apply(cfg *configuration) {
	_ = "STUB: not implemented"
	return
}

func (o debugOption) apply(cfg *configuration) { _ = "STUB: not implemented"; return }

func (o scanTimeoutOption) apply(cfg *configuration) { _ = "STUB: not implemented"; return }

func (o sleepAfterDisconnectOption) apply(cfg *configuration) { _ = "STUB: not implemented"; return }
