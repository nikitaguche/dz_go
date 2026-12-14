package main

import (
	//"demo/app-3/api"
	"demo/app-3/api"
	"demo/app-3/bins"
	"demo/app-3/config"

	//"demo/app-3/config"
	"demo/app-3/file"
	"demo/app-3/storage"
	"fmt"
)

type Api struct {
	config *config.Config
}

func NewApi(cfg *config.Config) *Api {
	return &Api{config: cfg}
}
func main() {

	db := file.NewFileDb("bins.json")
	st := storage.NewStorage(db)

	bin, err := bins.NewBin("1", false, "test")
	if err != nil {
		return
	}
	list, err := bins.NewBinList(bin)
	if err != nil {
		return
	}

	if err := st.SaveBins(list); err != nil {
		fmt.Println(err)
		return
	}
	saved, err := st.ReadBins()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(saved)
	cfg := config.GetKey()
	a := api.NewApi(*cfg)
	fmt.Println(a)

}
