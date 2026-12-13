package main

import (
	"fmt"
	"strings"

	//"math/rand/v2"
	"demo/password/account"
	"demo/password/encryptor"
	"demo/password/errors"
	"demo/password/files"

	"github.com/fatih/color"
	"github.com/joho/godotenv"
)

var menu = map[string]func(*account.VaultWithDb){
	"1" : createAccount,
	"2" : findAccountByUrl,
	"3" : findAccountByLogin,
	"4" : deleteAccount,
}

var menuVariants = []string{
	"1. Создать аккаунт", 
	"2. Найти аккаунт по URL", 
	"3. Найти аккаунт по логину", 
	"4. Удалить аккаунт", 
	"5. Выход", 
	"Выберите вариант",
}


func main() {
	err := godotenv.Load()
	if err != nil{
		errors.PrintError("Не удалось найти env файл")
		//fmt.Println(err)
	}
	
	/*files.ReadFile()
	files.WriteFile("Привет, я файл!", "/Users/nikita_guche/Desktop/1/file22.txt")*/
	fmt.Println("Система для хранения данных аккаунтов")
	vault := account.NewVault(files.NewJsonDb("/Users/nikita_guche/Desktop/1/data.vault"), *encryptor.NewEncryptor())
	//vault := account.NewVault(cloud.NewCloudDb("https://f.ru"))
	
Menu:
	for {
		vybor := promtData(menuVariants...)
		menuFunc := menu[vybor]
		if menuFunc == nil{
			break Menu
		}
		menuFunc(vault)
		/*switch vybor {
		case "1":
			createAccount(vault)
			fmt.Println("Аккаунт успешно создан")
		case "2":
			findAccount(vault)
			fmt.Println("Аккаунт успешно найден")
		case "3":
			deleteAccount(vault)
		case "4":
			fmt.Println("Выход...")
			break Menu
		default:
			fmt.Println("Произошла ошибка. Попробуйте ещё раз")
		}*/

	}

}
func findAccountByUrl(vault *account.VaultWithDb) {
	link := promtData("Введите URL для поиска ")
	accounts := vault.FindAccounts(link, checkUrl)
	outputResult(&accounts)

}

func findAccountByLogin(vault *account.VaultWithDb) {
	login := promtData("Введите логин для поиска ")
	accounts := vault.FindAccounts(login, func(acc account.Account, str string) bool{
		return strings.Contains(acc.Login, str)
	})
	outputResult(&accounts)
}

func outputResult(accounts *[]account.Account){
	if len(*accounts) == 0 {
		errors.PrintError("Данные не найдены!")
	}
	for _, account := range *accounts {
		account.Output()
	}
}

func checkUrl(acc account.Account, str string) bool {
	return strings.Contains(acc.Url, str)
}

func deleteAccount(vault *account.VaultWithDb) {
	link := promtData("Введите URL для удаления данных ")
	isDeleted := vault.DeleteAccountByURL(link)
	if isDeleted {
		color.Green("Удалено")
	} else {
		errors.PrintError("Не найдено")
	}
}

func createAccount(vault *account.VaultWithDb) {
	login := promtData("Введите логин: ")
	password := promtData("Введите пароль: ")
	url := promtData("Введите URL: ")
	myAccount, err := account.NewAccount(login, password, url)
	if err != nil {
		return
	}

	vault.AddAccount(*myAccount)

}

func promtData(promt ...string) string {
	for i, line := range promt{
		if i == len(promt) - 1{
			fmt.Printf("%v: ", line)
		}else{
			fmt.Println(line)
		}
	}
	var res string
	fmt.Scanln(&res)
	return res
}
