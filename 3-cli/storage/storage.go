package storage

import (
    "encoding/json"

    "demo/app-3/bins"
)

// Db — абстракция хранилища. Storage знает только о ней,
// а не о файлах, облаке и т.п.
type Db interface {
    Read() ([]byte, error)
    Write([]byte) error
}

type Storage struct {
    db Db
}

func NewStorage(db Db) *Storage {
    return &Storage{db: db}
}

func (s *Storage) SaveBins(list *bins.BinList) error {
    data, err := json.Marshal(list)
    if err != nil {
        return err
    }
    return s.db.Write(data)
}

func (s *Storage) ReadBins() (*bins.BinList, error) {
    data, err := s.db.Read()
    if err != nil {
        return nil, err
    }
    var list bins.BinList
    if err := json.Unmarshal(data, &list); err != nil {
        return nil, err
    }
    return &list, nil
}