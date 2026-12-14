package api

import (
	"demo/app-3/config"
	"fmt"
	"io"
	"net/http"
)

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
	return nil, nil
}

func (a *Api) GetBin(id string) ([]byte, error) {
	// 1. Собрать URL
	url := "https://api.jsonbin.io/v3/b/" + id

	// 2. Создать запрос
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	// 3. Добавить заголовок X-Master-Key
	req.Header.Add("X-Master-Key", a.config.Key)

	// 4. Отправить запрос и закрыть тело ответа после выполнения функции
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 5. Проверить статус-код и прочитать тело ответа
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ошибка при получении бина: статус %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func (a *Api) UpdateBin(id string, data []byte) ([]byte, error) {
	return nil, nil
}
