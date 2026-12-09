package storage

import (
    "encoding/json"
    "errors"
    "os"

    "demo/app-3/bins"
    "demo/app-3/file"
)


func SaveBins(list *bins.BinList, path string) error {
	    if !file.IsJSON(path) {
        return errors.New("файл не является json")
    }
    data, err := json.Marshal(list)
    if err != nil {
        return err
    }
    return os.WriteFile(path, data, 0644)
}

func ReadBins(path string) (*bins.BinList, error) {
    if !file.IsJSON(path) {
        return nil, errors.New("файл не является json")
    }
    data, err := file.ReadFile(path)
    if err != nil {
        return nil, err
    }
    var list bins.BinList
    err = json.Unmarshal(data, &list)
    if err != nil {
        return nil, err
    }
    return &list, nil
}