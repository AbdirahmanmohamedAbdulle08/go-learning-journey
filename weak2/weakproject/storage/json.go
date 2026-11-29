package storage

import (
	"bank-account-system/account"
	"encoding/json"
	"errors"
	"os"
)

const filePath = "data/accounts.json"

func SaveAccounts(accounts []account.Account) error {
	if err := os.MkdirAll("data", 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(accounts, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0644)
}

func LoadAccounts() ([]account.Account, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || len(data) == 0 {
			return []account.Account{}, nil
		}
		return nil, err
	}

	if len(data) == 0 {
		return []account.Account{}, nil
	}

	var accounts []account.Account
	err = json.Unmarshal(data, &accounts)
	if err != nil {
		return nil, err
	}

	return accounts, nil
}
