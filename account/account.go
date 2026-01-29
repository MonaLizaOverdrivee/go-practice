package account

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net/url"
	"time"
)

type timestamp struct {
	createdAt time.Time
	updatedAt time.Time
}
type account struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	url      string
	timestamp
}

func (acc *account) GetByte() []byte {
	json, _ := json.Marshal(acc)

	return json
}

var vak = []rune("qwertyuiopasdfghjklzxcvbnmQWERTYUIOPASDFGHJKLZXCVBNM1234567890!@#$%^&*()_+")

func (acc *account) generetePassword(passLength int) {
	passByRune := make([]rune, passLength)

	for i := range passByRune {
		passByRune[i] = vak[rand.IntN(len(vak))]
	}

	acc.Password = string(passByRune)
}

func NewAccount(login, urlstring string) (*account, error) {
	_, urlError := url.ParseRequestURI(urlstring)

	switch {
	case login == "":
		return nil, errors.New("invalid login")
	case urlError != nil:
		return nil, errors.New("invalid url")
	}

	newAcc := &account{
		Login: login,
		url:   urlstring,
		timestamp: timestamp{
			createdAt: time.Now(),
			updatedAt: time.Now(),
		},
	}

	newAcc.generetePassword(12)

	return newAcc, nil
}
