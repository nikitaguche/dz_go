package files

import (
	"fmt"
	"os"
)

func ReadFile(name string)([]byte, error){
	data, err := os.ReadFile(name)
	if err != nil{
		fmt.Println("ReadFile error:", err)
		return nil, err
	}
	//4fmt.Println(string(data))
	return data, nil

}

func WriteFile(content []byte, name string){
	file, err := os.Create(name)
	if err != nil{
		fmt.Println("Create error:", err)
	}
	_, err = file.Write(content)
	defer file.Close()
	if err != nil{
		
		fmt.Println("WriteString error:", err)
	}
	fmt.Println("Запись успешна!")

}