package render

import (
	"path/filepath"
)

type FileSystem interface {
	Walk(root string, walkFn filepath.WalkFunc) error
	ReadFile(filename string) ([]byte, error)
}

type LocalFileSystem struct{}

func (LocalFileSystem) Walk(root string, walkFn filepath.WalkFunc) error {
	_ = "STUB: not implemented"
	return nil
}

func (LocalFileSystem) ReadFile(filename string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
