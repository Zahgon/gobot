package system

import (
	"unsafe"

	"golang.org/x/sys/unix"
)

type SyscallErrno unix.Errno

const (
	Syscall_SYS_IOCTL = unix.SYS_IOCTL
	Syscall_EINVAL    = unix.EINVAL
	Syscall_EBUSY     = unix.EBUSY
	Syscall_EFAULT    = unix.EFAULT
)

type nativeSyscall struct{}

//nolint:nonamedreturns // useful here
func (sys *nativeSyscall) syscall(
	trap uintptr,
	f File,
	signal uintptr,
	payload unsafe.Pointer,
	address uint16,
) (r1, r2 uintptr, err SyscallErrno) {
	_ = "STUB: not implemented"
	return 0, 0, *new(SyscallErrno)
}

func (e SyscallErrno) Error() string { _ = "STUB: not implemented"; return "" }
