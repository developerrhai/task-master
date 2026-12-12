// Package storage keeps uploaded files on local disk. Keys are built by the server only.
package storage

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

var ErrNotFound = errors.New("storage: not found")

type Local struct{ dir string }

func NewLocal(dir string) *Local { return &Local{dir: dir} }

func (l *Local) Put(key string, data []byte) error {
	path := filepath.Join(l.dir, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o640)
}

func (l *Local) Get(key string) ([]byte, error) {
	data, err := os.ReadFile(filepath.Join(l.dir, filepath.FromSlash(key)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}
	return data, err
}
