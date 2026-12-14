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

func CreateBin(data []byte, name string){}
func GetBin(id string){}
func UpdateBin(id string, data []byte){}
