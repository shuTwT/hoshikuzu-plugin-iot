package iot

import (
	"embed"
	"io/fs"
)

type EmbedFSImpl struct {
	fs embed.FS
}

func NewEmbedFSImpl(fs embed.FS) *EmbedFSImpl {
	return &EmbedFSImpl{fs: fs}
}

func (e *EmbedFSImpl) GetFile(path string) ([]byte, error) {
	return e.fs.ReadFile(path)
}

func (e *EmbedFSImpl) ListFiles() ([]string, error) {
	var files []string
	err := fs.WalkDir(e.fs, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}
