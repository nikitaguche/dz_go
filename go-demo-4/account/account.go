package account

import (
	
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"time"
)
type Account struct{
	Login string `json:"login"`
	Password string `json:"password"`
	Url string`json:"url"`
	CreateAt time.Time`json:"createAt"`
	UpdateAt time.Time`json:"updateAt"`
}

var letterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890!№%:,.;()")
func (acc Account) Output(){
	fmt.Println(acc.Login)
	fmt.Println(acc.Password)
	fmt.Println(acc.Url)
}


func (acc *Account) generatePassword(n int){
res := make([]rune, n)
for i:= range(res){
	res[i] = letterRunes[rand.IntN(len(letterRunes))]
}
acc.Password = string(res)
}

/*
func newAccount(login, password, urlString string) (*account, error){

	_, err := url.ParseRequestURI(urlString)
	newAcc := &account{
		password : password,
		url : urlString,
		login : login,
	}
	switch{
	case (login == "")  && (err != nil):
		fmt.Println("Неверно введены все данные")
		return nil, errors.New("Invalid Data")
	case (login == ""):
		fmt.Println("Неверно введен логин")
		return nil, errors.New("Invalid login ")
	case (err != nil):
		fmt.Println("Неверный формат URL")
		return nil, errors.New("Invalid UR")
	case password == "":
		newAcc.generatePassword(12)
		return newAcc, nil
	default:
		return newAcc, nil
	}

}*/

func NewAccount(login, password, urlString string) (*Account, error){

	_, err := url.ParseRequestURI(urlString)
	newAcc := &Account{
		CreateAt : time.Now(),
		UpdateAt : time.Now(),
		Password : password,
		Url : urlString,
		Login : login,
	}
	switch{
	case (login == "")  && (err != nil):
		fmt.Println("Неверно введены все данные")
		return nil, errors.New("Invalid Data")
	case (login == ""):
		fmt.Println("Неверно введен логин")
		return nil, errors.New("Invalid login ")
	case (err != nil):
		fmt.Println("Неверный формат URL")
		return nil, errors.New("Invalid UR")
	case password == "":
		newAcc.generatePassword(12)
		return newAcc, nil
	default:
		return newAcc, nil
	}

}