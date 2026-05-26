//go:build go1.16
// +build go1.16

package render

import (
	"embed"
	"io/fs"
	"path/filepath"
)

// EmbedFileSystem implements FileSystem on top of an embed.FS.
type EmbedFileSystem struct {
	embed.FS
}

var _ FileSystem = &EmbedFileSystem{}

func (e *EmbedFileSystem) Walk(root string, walkFn filepath.WalkFunc) error {
	_ = "STUB: not implemented"
	return nil
}

type tmplFS struct {
	fs.FS
}

func (tfs tmplFS) Walk(root string, walkFn filepath.WalkFunc) error {
	_ = "STUB: not implemented"
	return nil
}

func (tfs tmplFS) ReadFile(filename string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// FS converts io/fs.FS to FileSystem.
func FS(oriFS fs.FS) FileSystem {
	_ = "STUB: not implemented" //nolint:ireturn
	return *new(FileSystem)
}
