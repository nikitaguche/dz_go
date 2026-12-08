package main

import (
	"fmt"
	//"math/rand/v2"
	"demo/password/account"
	"github.com/fatih/color"
)

func main(){
	/*files.ReadFile()
	files.WriteFile("Привет, я файл!", "/Users/nikita_guche/Desktop/1/file22.txt")*/
	fmt.Println("Система для хранения данных аккаунтов")
	vault := account.NewVault()

	Menu:
	for{
		vybor := GetMenu()
		switch(vybor){
		case 0:
			fmt.Println("Введено неверное значение. Попробуйте ещё раз")
		case 1:
				createAccount(vault)
				fmt.Println("Аккаунт успешно создан")
		case 2:
				findAccount(vault)
				fmt.Println("Аккаунт успешно найден")
		case 3:
				deleteAccount(vault)
		case 4:
				fmt.Println("Выход...")
			break Menu
		default:	
			fmt.Println("Произошла ошибка. Попробуйте ещё раз")
		}

	}
	
	
	
}
func findAccount(vault *account.Vault){
	link := promtData("Введите URL для поиска ")
	accounts := vault.FindAccountsByURL(link)
	if len(accounts) == 0{
		fmt.Println("Данные не найдены!")
	}
	for _, account := range(accounts){
		account.Output()
	}
	


}
func deleteAccount(vault *account.Vault){
	link := promtData("Введите URL для удаления данных ")
	isDeleted := vault.DeleteAccountByURL(link)
	if isDeleted{
		color.Green("Удалено")
	}else{
		color.Red("Не найдено")
	}
}
func GetMenu()(value uint8){
	fmt.Printf("Выберите вариант:\n1: Создать аккаунт\n2: Найти аккаунт\n3: Удалить аккаунт\n4: Выход\n")
	fmt.Scan(&value)
	if(value < 1 || value > 4){
		return 0
	}
	return value
}
func createAccount(vault *account.Vault){
	login := promtData("Введите логин: ")
	password := promtData("Введите пароль: ")
	url := promtData("Введите URL: ")
    myAccount , err := account.NewAccount(login, password, url)
	if err!= nil{
		return
	}

	vault.AddAccount(*myAccount)
	
}

func promtData (promt string) string{
	color.Red(promt)
	var res string
	fmt.Scanln(&res)
	return res
}

