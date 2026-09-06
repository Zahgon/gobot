package adaptors

type BusNumberValidator struct {
	validNumbers []int
}

func NewBusNumberValidator(validNumbers []int) *BusNumberValidator {
	_ = "STUB: not implemented"
	return nil
}

func (bnv *BusNumberValidator) Validate(busNr int) error { _ = "STUB: not implemented"; return nil }
