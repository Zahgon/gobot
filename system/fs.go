package system

import (
	"os"
)

type nativeFilesystem struct{}

func (fs *nativeFilesystem) openFile(name string, flag int, perm os.FileMode) (File, error) {
	_ = "STUB: not implemented"
	return *new(File), nil
}

func (fs *nativeFilesystem) stat(name string) (os.FileInfo, error) {
	_ = "STUB: not implemented"
	return *new(os.FileInfo), nil
}

func (fs *nativeFilesystem) find(baseDir string, pattern string) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (fs *nativeFilesystem) readFile(name string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
