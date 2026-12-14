package main

import (
	"demo/app-3/api"
	"demo/app-3/bins"
	"demo/app-3/config"
	"demo/app-3/file"
	"demo/app-3/storage"
	"flag"
	"fmt"
)

type Api struct {
	config *config.Config
}

func NewApi(cfg *config.Config) *Api {
	return &Api{config: cfg}
}
func main() {
	create := flag.Bool("create", false, "создать bin")
	get := flag.Bool("get", false, "получить bin")
	update := flag.Bool("update", false, "обновить bin")

	id := flag.String("create", "", "id")
	name := flag.String("get", "", "name")
	filePath := flag.String("update", "", "filePath")
	flag.Parse()

	a := api.NewApi(*config.GetKey())
	switch {
	case *create:
		// вызов POST-метода из api.Api
		file.NewFileDb(*filePath).Read()
		//api.CreateBin()
	case *get:
		// вызов GET-метода из api.Api
		//api.GetBin()
		file.NewFileDb(*filePath).Read()
	case *update:
		// вызов PUT-метода из api.Api
		//api.UpdateBin()
		file.NewFileDb(*filePath).Read()
	}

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
	b := api.NewApi(*cfg)
	fmt.Println(b)

}
