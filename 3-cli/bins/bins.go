package bins

import (
	"errors"
	"fmt"
	"time"
)
type Bin struct{
	Id string
	Private  bool
	CreatedAt time.Time
	Name string
}
type BinList struct {
    Bins []Bin `json:"bins"`
}
func NewBin (id string, private  bool, name string) (*Bin, error){
	if id == "" || name == ""{
		fmt.Println("Неверно введены все данные")
		return nil, errors.New("Invalid Data")
	}
	return &Bin{
		Id : id,
		Private : private,
		CreatedAt : time.Now(),
		Name : name,
	}, nil
}
func NewBinList(m *Bin)(*BinList, error){
	if  m == nil{
		fmt.Println("Bin пустой")
		return nil, errors.New("Invalid Data")
	}
	return &BinList{
    Bins: []Bin{*m},
}, nil
}