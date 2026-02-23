package main

import (
	"fmt"
	"go/demo-4/account"
	"os"
	"strings"

	"github.com/lpernett/godotenv"
)

var menu = map[string]func(){
	"1": setNewElement,
	"2": searchAccountByUrl,
	"3": seartchAccountByLogin,
	"4": deleteAccount,
}

func main() {
	godotenv.Load()

	for _, value := range os.Environ() {
		fmt.Println(strings.SplitN(value, "=", 2)[0])
	}

	for {
		actions := pomptUser(
			"1. Добавить элемент",
			"2. Поиск по URL",
			"3. Поиск по логину",
			"4. Удалить",
			"5. Выход",
			"Выберете действие",
		)

		action := menu[actions]

		if action == nil {
			return
		}

		action()

		fmt.Println()
	}
}

func pomptUser[T any](prompt ...T) string {

	for idx, value := range prompt {
		if idx != len(prompt)-1 {
			fmt.Println(value)

			continue
		}

		fmt.Printf("%v: ", value)
	}
	var inputValue string
	fmt.Scanln(&inputValue)
	return inputValue
}

func setNewElement() {
	login := pomptUser("Укажите логин")
	url := pomptUser("Укажите url")

	newAcc, err := account.NewAccount(login, url)

	if err != nil {
		fmt.Println(err)
		return
	}

	account.AddNewAccount(newAcc)
}

func searchAccountByUrl() {
	searchQuery := pomptUser("Поиск")

	account.SearchAccount(func(acc account.Account) bool {
		return strings.Contains(acc.Url, searchQuery)
	})
}

func seartchAccountByLogin() {
	searchQuery := pomptUser("Поиск")

	account.SearchAccount(func(acc account.Account) bool {
		return strings.Contains(acc.Login, searchQuery)
	})
}

func deleteAccount() {
	url := pomptUser("Введите url")

	account.DeleteAccount(url)
}
