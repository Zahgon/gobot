package system

import (
	"fmt"
	"os"
)

var (
	_ File       = (*MockFile)(nil)
	_ filesystem = (*MockFilesystem)(nil)
)

type MockFilesystem struct {
	Seq            int
	Files          map[string]*MockFile
	WithReadError  bool
	WithWriteError bool
	WithCloseError bool
	numCallsWrite  int
	numCallsRead   int
}

type MockFile struct {
	Contents           string
	Seq                int
	Opened             bool
	Closed             bool
	fd                 uintptr
	simulateWriteError error
	simulateReadError  error

	fs *MockFilesystem
}

var (
	errRead  = fmt.Errorf("read error")
	errWrite = fmt.Errorf("write error")
	errClose = fmt.Errorf("close error")
)

func (f *MockFile) Write(b []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (f *MockFile) Seek(offset int64, whence int) (int64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (f *MockFile) WriteString(s string) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (f *MockFile) Sync() error { _ = "STUB: not implemented"; return nil }

func (f *MockFile) Read(b []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (f *MockFile) ReadAt(b []byte, off int64) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (f *MockFile) Fd() uintptr { _ = "STUB: not implemented"; return 0 }

func (f *MockFile) Close() error { _ = "STUB: not implemented"; return nil }

func newMockFilesystem(items []string) *MockFilesystem { _ = "STUB: not implemented"; return nil }

func (fs *MockFilesystem) openFile(name string, _ int, _ os.FileMode) (File, error) {
	_ = "STUB: not implemented"
	return *new(File), nil
}

func (fs *MockFilesystem) stat(name string) (os.FileInfo, error) {
	_ = "STUB: not implemented"
	return *new(os.FileInfo), nil
}

func (fs *MockFilesystem) find(baseDir string, pattern string) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (fs *MockFilesystem) readFile(name string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (fs *MockFilesystem) next() int { _ = "STUB: not implemented"; return 0 }

func (fs *MockFilesystem) Add(name string) *MockFile { _ = "STUB: not implemented"; return nil }
