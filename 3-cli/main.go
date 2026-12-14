package main

import (
	"demo/app-3/api"
	"demo/app-3/config"
	"demo/app-3/file"
	"flag"
	"fmt"
)

func main() {
	create := flag.Bool("create", false, "создать bin")
	get := flag.Bool("get", false, "получить bin")
	update := flag.Bool("update", false, "обновить bin")

	id := flag.String("id", "", "id bin")
	name := flag.String("name", "", "name bin")
	filePath := flag.String("file", "", "путь к файлу bin")
	flag.Parse()

	a := api.NewApi(*config.GetKey())

	switch {
	case *create:
		data, err := file.NewFileDb(*filePath).Read()
		if err != nil {
			fmt.Println(err)
			return
		}
		res, err := a.CreateBin(data, *name)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(string(res))

	case *get:
		data, err := a.GetBin(*id)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(string(data))

	case *update:
		data, err := file.NewFileDb(*filePath).Read()
		if err != nil {
			fmt.Println(err)
			return
		}
		res, err := a.UpdateBin(*id, data)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(string(res))

	default:
		flag.Usage()
	}
}
