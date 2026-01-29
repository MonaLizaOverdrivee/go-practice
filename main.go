package main

import (
	"fmt"
	"go/demo-4/account"
)

func main() {
	login := pomptUser("Укажите логин: ")
	url := pomptUser("Укажите url: ")

	acc, err := account.NewAccount(login, url)

	if err != nil {
		fmt.Println(err)
		return
	}
	j := acc.GetByte()
	fmt.Println(string(j))
	fmt.Println(acc)

}

func pomptUser(prompt string) string {
	fmt.Print(prompt)
	var inputValue string
	fmt.Scanln(&inputValue)
	return inputValue
}
