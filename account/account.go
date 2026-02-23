package account

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/demo-4/file"
	"math/rand/v2"
	"net/url"
	"time"

	"github.com/fatih/color"
)

type timestamp struct {
	CreatedAt time.Time
	UpdatedAt time.Time
}
type Account struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	Url      string
	timestamp
}

func (acc *Account) GetByte() []byte {
	json, _ := json.Marshal(*acc)

	return json
}

var vak = []rune("qwertyuiopasdfghjklzxcvbnmQWERTYUIOPASDFGHJKLZXCVBNM1234567890!@#$%^&*()_+")

func (acc *Account) generetePassword(passLength int) {
	passByRune := make([]rune, passLength)

	for i := range passByRune {
		passByRune[i] = vak[rand.IntN(len(vak))]
	}

	acc.Password = string(passByRune)
}

func NewAccount(login, urlstring string) (*Account, error) {
	_, urlError := url.ParseRequestURI(urlstring)

	switch {
	case login == "":
		return nil, errors.New("invalid login")
	case urlError != nil:
		return nil, errors.New("invalid url")
	}

	newAcc := &Account{
		Login: login,
		Url:   urlstring,
		timestamp: timestamp{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	newAcc.generetePassword(12)

	return newAcc, nil
}

func GetAccounts() []Account {
	accountsByByte := file.ReadFile("accounts.json")
	var accounts []Account
	json.Unmarshal(accountsByByte, &accounts)

	return accounts
}

func AddNewAccount(newAccount *Account) {
	accounts := GetAccounts()

	newAccaunts := append(accounts, *newAccount)

	writeAccountsInJson(newAccaunts)
}

func SearchAccount(searchHandler func(acc Account) bool) {
	accounts := GetAccounts()

	searchResult := []Account{}

	for _, value := range accounts {
		hasSearchQuery := searchHandler(value)

		if !hasSearchQuery {
			continue
		}

		searchResult = append(searchResult, value)
	}

	if len(searchResult) == 0 {
		fmt.Println("Нет совпадений!")

		return
	}

	fmt.Println("Найдено элементов: ", len(searchResult))

	for _, value := range searchResult {
		color.Cyan("------------")
		fmt.Println("login:", value.Login)
		fmt.Println("url:", value.Url)
		fmt.Println("createdAt:", value.CreatedAt)
		fmt.Println("updatedAt:", value.UpdatedAt)
	}
}

func DeleteAccount(url string) {
	accounts := GetAccounts()
	deletedIndex := -1

	for index, value := range accounts {
		if value.Url == url {
			deletedIndex = index
			break
		}
	}

	if deletedIndex == -1 {
		return
	}

	accounts = append(accounts[:deletedIndex], accounts[deletedIndex+1:]...)

	writeAccountsInJson(accounts)
}

func writeAccountsInJson(accounts []Account) {
	newJsonByByte, _ := json.Marshal(accounts)

	file.WriteFile(newJsonByByte, "accounts.json")
}
