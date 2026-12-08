package account

import (
	"errors"
	"fmt"
	"unicode"
)

type Account struct {
	AccountNumber string  `json:"account_number"`
	Owner         string  `json:"owner"`
	Balance       float64 `json:"balance"`
}

func NewAccount(number, owner string, balance float64) (Account, error) {
	if len(number) == 0 {
		return Account{}, errors.New("account number cannot be empty")
	}
	for _, r := range number {
		if !unicode.IsDigit(r) {
			return Account{}, errors.New("account number must contain only numbers")
		}
	}

	if balance < 0 {
		balance = 0
	}

	return Account{
		AccountNumber: number,
		Owner:         owner,
		Balance:       balance,
	}, nil
}

func (a Account) Display() {
	fmt.Printf("Account Number: %s\n", a.AccountNumber)
	fmt.Printf("Owner: %s\n", a.Owner)
	fmt.Printf("Balance: $%.2f\n", a.Balance)
}

func (a Account) GetBalance() float64 {
	return a.Balance
}
