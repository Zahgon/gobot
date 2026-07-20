package system

import (
	"os"
	"unsafe"

	"gobot.io/x/gobot/v2"
)

type digitalPinAccesserType int

const (
	digitalPinAccesserTypeCdev digitalPinAccesserType = iota
	digitalPinAccesserTypeSysfs
)

type spiBusAccesserType int

const (
	spiBusAccesserTypePeriphio spiBusAccesserType = iota
	spiBusAccesserTypeGPIO
)

type File interface {
	Write(b []byte) (n int, err error)
	WriteString(s string) (ret int, err error)
	Sync() error
	Read(b []byte) (n int, err error)
	ReadAt(b []byte, off int64) (n int, err error)
	Seek(offset int64, whence int) (ret int64, err error)
	Fd() uintptr
	Close() error
}

type filesystem interface {
	openFile(name string, flag int, perm os.FileMode) (file File, err error)
	stat(name string) (os.FileInfo, error)
	find(baseDir string, pattern string) (dirs []string, err error)
	readFile(name string) (content []byte, err error)
}

type systemCaller interface {
	syscall(
		trap uintptr,
		f File,
		signal uintptr,
		payload unsafe.Pointer,
		address uint16,
	) (r1, r2 uintptr, err SyscallErrno)
}

type digitalPinAccesser interface {
	isType(accesserType digitalPinAccesserType) bool
	isSupported() bool
	createPin(chip string, pin int, o ...func(gobot.DigitalPinOptioner) bool) gobot.DigitalPinner
	setFs(fs filesystem)
}

type spiAccesser interface {
	isType(accesserType spiBusAccesserType) bool
	isSupported() bool
	createDevice(busNum, chipNum, mode, bits int, maxSpeed int64) (gobot.SpiSystemDevicer, error)
}

type accesserConfiguration struct {
	debug           bool
	debugSpi        bool
	debugDigitalPin bool
	useGpioSysfs    *bool
	spiGpioConfig   *spiGpioConfig
}

type Accesser struct {
	accesserCfg      *accesserConfiguration
	sys              systemCaller
	fs               filesystem
	digitalPinAccess digitalPinAccesser
	spiAccess        spiAccesser
}

func NewAccesser(options ...AccesserOptionApplier) *Accesser { _ = "STUB: not implemented"; return nil }

func (a *Accesser) AddAnalogSupport() { _ = "STUB: not implemented"; return }

func (a *Accesser) AddPWMSupport() { _ = "STUB: not implemented"; return }

func (a *Accesser) AddDigitalPinSupport(options ...AccesserOptionApplier) {
	_ = "STUB: not implemented"
	return
}

func (a *Accesser) HasDigitalPinSysfsAccess() bool { _ = "STUB: not implemented"; return false }

func (a *Accesser) HasDigitalPinCdevAccess() bool { _ = "STUB: not implemented"; return false }

func (a *Accesser) AddI2CSupport() { _ = "STUB: not implemented"; return }

func (a *Accesser) AddSPISupport(options ...AccesserOptionApplier) {
	_ = "STUB: not implemented"
	return
}

func (a *Accesser) HasSpiPeriphioAccess() bool { _ = "STUB: not implemented"; return false }

func (a *Accesser) HasSpiGpioAccess() bool { _ = "STUB: not implemented"; return false }

func (a *Accesser) AddOneWireSupport() { _ = "STUB: not implemented"; return }

func (a *Accesser) UseMockDigitalPinAccess() *mockDigitalPinAccess {
	_ = "STUB: not implemented"
	return nil
}

func (a *Accesser) UseMockSyscall() *mockSyscall { _ = "STUB: not implemented"; return nil }

func (a *Accesser) UseMockFilesystem(files []string) *MockFilesystem {
	_ = "STUB: not implemented"
	return nil
}

func (a *Accesser) UseMockSpi() *MockSpiAccess { _ = "STUB: not implemented"; return nil }

func (a *Accesser) NewDigitalPin(chip string, pin int,
	options ...func(gobot.DigitalPinOptioner) bool,
) gobot.DigitalPinner {
	_ = "STUB: not implemented"
	return *new(gobot.DigitalPinner)
}

func (a *Accesser) NewPWMPin(path string, pin int, polNormIdent string, polInvIdent string) gobot.PWMPinner {
	_ = "STUB: not implemented"
	return *new(gobot.PWMPinner)
}

func (a *Accesser) NewAnalogPin(path string, w bool, readBufLen uint16) gobot.AnalogPinner {
	_ = "STUB: not implemented"
	return *new(gobot.AnalogPinner)
}

func (a *Accesser) NewSpiDevice(busNum, chipNum, mode, bits int, maxSpeed int64) (gobot.SpiSystemDevicer, error) {
	_ = "STUB: not implemented"
	return *new(gobot.SpiSystemDevicer), nil
}

func (a *Accesser) NewOneWireDevice(familyCode byte, serialNumber uint64) (gobot.OneWireSystemDevicer, error) {
	_ = "STUB: not implemented"
	return *new(gobot.OneWireSystemDevicer), nil
}

func (a *Accesser) OpenFile(name string, flag int, perm os.FileMode) (File, error) {
	_ = "STUB: not implemented"
	return *new(File), nil
}

func (a *Accesser) Stat(name string) (os.FileInfo, error) {
	_ = "STUB: not implemented"
	return *new(os.FileInfo), nil
}

func (a *Accesser) Find(baseDir string, pattern string) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (a *Accesser) ReadFile(name string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
