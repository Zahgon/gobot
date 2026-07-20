package system

import (
	"unsafe"
)

type mockSyscall struct {
	lastTrap   uintptr
	lastFile   File
	lastSignal uintptr
	devAddress uintptr
	smbus      *i2cSmbusIoctlData
	sliceSize  uint8
	dataSlice  []byte
	Impl       func(trap, a1, a2 uintptr, a3 unsafe.Pointer) (r1, r2 uintptr, err SyscallErrno)
}

//nolint:nonamedreturns // useful here
func (sys *mockSyscall) syscall(
	trap uintptr,
	f File,
	signal uintptr,
	payload unsafe.Pointer,
	address uint16,
) (r1, r2 uintptr, err SyscallErrno) {
	_ = "STUB: not implemented"
	return 0, 0, *new(SyscallErrno)
}

func (sys *mockSyscall) retrieveSliceSize() uint8 { _ = "STUB: not implemented"; return 0 }
