package storage
import (

"encoding/json"

"demo/app-3/bins"
)

func (s Storage) SaveBins(list bins.BinList) error {

data, err := json.Marshal(list)
if err != nil {
    return err
}
return s.db.Write(data)
}

func (s Storage) ReadBins() (bins.BinList, error) {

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

