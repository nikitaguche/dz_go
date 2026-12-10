package main

import (
	"fmt"
	//"math/rand/v2"
	"demo/password/account"
	"demo/password/files"
	"demo/password/errors"
	"github.com/fatih/color"
)

func main() {
	errors.PrintError(1)
	/*files.ReadFile()
	files.WriteFile("Привет, я файл!", "/Users/nikita_guche/Desktop/1/file22.txt")*/
	fmt.Println("Система для хранения данных аккаунтов")
	vault := account.NewVault(files.NewJsonDb("/Users/nikita_guche/Desktop/1/data.json"))
	//vault := account.NewVault(cloud.NewCloudDb("https://f.ru"))

Menu:
	for {
		vybor := promtData([]string{"1: Создать аккаунт", "2: Найти аккаунт", "3: Удалить аккаунт", "4: Выход", "Выберите вариант:"})
		switch vybor {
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
		}

	}

}
func findAccount(vault *account.VaultWithDb) {
	link := promtData([]string{"Введите URL для поиска "})
	accounts := vault.FindAccountsByURL(link)
	if len(accounts) == 0 {
		errors.PrintError("Данные не найдены!")
	}
	for _, account := range accounts {
		account.Output()
	}

}
func deleteAccount(vault *account.VaultWithDb) {
	link := promtData([]string{"Введите URL для удаления данных "})
	isDeleted := vault.DeleteAccountByURL(link)
	if isDeleted {
		color.Green("Удалено")
	} else {
		errors.PrintError("Не найдено")
	}
}

func createAccount(vault *account.VaultWithDb) {
	login := promtData([]string{"Введите логин: "})
	password := promtData([]string{"Введите пароль: "})
	url := promtData([]string{"Введите URL: "})
	myAccount, err := account.NewAccount(login, password, url)
	if err != nil {
		return
	}

	vault.AddAccount(*myAccount)

}

func promtData[T any](promt []T) string {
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
