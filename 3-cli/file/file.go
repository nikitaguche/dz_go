package file

import (
    "errors"
    "os"
    "path/filepath"
)

var ErrNotJSON = errors.New("file is not json")

type FileDb struct {
    path string
}

func NewFileDb(path string) *FileDb {
    return &FileDb{path: path}
}

func IsJSON(path string) bool {
    return filepath.Ext(path) `==` ".json"
}

func (db *FileDb) Read() ([]byte, error) {
    if !IsJSON(db.path) {
        return nil, ErrNotJSON
    }
    return os.ReadFile(db.path)
}

func (db *FileDb) Write(content []byte) error {
    if !IsJSON(db.path) {
        return ErrNotJSON
    }
    return os.WriteFile(db.path, content, 0644)
}