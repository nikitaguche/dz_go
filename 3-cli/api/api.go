package api

import (
	"bytes"
	"demo/app-3/config"
	"fmt"
	"io"
	"net/http"
)

const baseURL = "https://api.jsonbin.io/v3/b"

type Api struct {
	config config.Config
}

func NewApi(cfg config.Config) *Api {
	return &Api{
		config: cfg,
	}
}

func Readfromconfig() *config.Config {
	return config.GetKey()
}

func (a *Api) CreateBin(data []byte, name string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPost, baseURL, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("X-Master-Key", a.config.Key)
	if name != "" {
		req.Header.Add("X-Bin-Name", name)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("ошибка при создании бина: статус %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func (a *Api) GetBin(id string) ([]byte, error) {
	url := baseURL + "/" + id

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("X-Master-Key", a.config.Key)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ошибка при получении бина: статус %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func (a *Api) UpdateBin(id string, data []byte) ([]byte, error) {
	url := baseURL + "/" + id

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("X-Master-Key", a.config.Key)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ошибка при обновлении бина: статус %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}
