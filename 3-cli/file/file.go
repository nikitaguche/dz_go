package file

import (
	"fmt"
	"os"
	"path/filepath"
)

func ReadFile(path string)([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil{
		fmt.Println("Error of ReadFile:", err)
		return nil, err
	}
	return data, nil
}

func IsJSON(path string) bool {
	if filepath.Ext(path) == ".json"{
		return true
	}else{
		return false
	}
}

type FileDb struct {
    path string
}

func NewFileDb(path string) *FileDb { 
	return &FileDb{
		path: path
		} 
	}

func (db *FileDb) Read() ([]byte, error) { 
	return os.ReadFile(db.path) 
}
func (db *FileDb) Write(content []byte) error { 
	return os.WriteFile(db.path, content, 0644) 
}