package api

import "demo/app-3/config"
type Api struct{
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

func (a *Api) CreateBin(data []byte, name string) ([]byte, error){}

func GetBin(id string){}
func UpdateBin(id string, data []byte){}
