package account

import "fmt"

type Account struct {
	AccountNumber string  `json:"account_number"`
	Owner         string  `json:"owner"`
	Balance       float64 `json:"balance"`
}

func NewAccount(number, owner string, balance float64) Account {
	if balance < 0 {
		balance = 0
	}
	return Account{
		AccountNumber: number,
		Owner:         owner,
		Balance:       balance,
	}
}
func (a Account) Display() {
	fmt.Printf("Account Number: %s\n", a.AccountNumber)
	fmt.Printf("Owner: %s\n", a.Owner)
	fmt.Printf("Balance: $%.2f\n", a.Balance)
}

func (a Account) GetBalance() float64 {
	return a.Balance
}
