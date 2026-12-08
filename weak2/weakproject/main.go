package main

import (
	"bank-account-system/account"
	"bank-account-system/storage"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

func findAccountIndex(accounts []account.Account, number string) int {
	for i, acc := range accounts {
		if acc.AccountNumber == number {
			return i
		}
	}
	return -1
}

func readInput(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func isOnlyNumbers(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func main() {
	accounts, err := storage.LoadAccounts()
	if err != nil {
		fmt.Println("Warning: Could not load existing accounts:", err)
		accounts = []account.Account{}
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n===== BANK ACCOUNT SYSTEM =====")
		fmt.Println("1. Create Account")
		fmt.Println("2. View Account")
		fmt.Println("3. Deposit Money")
		fmt.Println("4. Withdraw Money")
		fmt.Println("5. Check Balance")
		fmt.Println("6. Save Accounts")
		fmt.Println("7. Exit")

		choice := readInput(reader, "\nSelect an option: ")

		switch choice {
		case "1":
			fmt.Println("\n===== CREATE ACCOUNT =====")
			number := readInput(reader, "Enter Account Number: ")
			if !isOnlyNumbers(number) {
				fmt.Println("Error: Account number must contain only numbers (e.g., 618991)!")
				continue
			}

			if findAccountIndex(accounts, number) != -1 {
				fmt.Println("Error: Account number already exists!")
				continue
			}

			owner := readInput(reader, "Enter Owner Name: ")
			balStr := readInput(reader, "Enter Initial Balance: ")
			balance, err := strconv.ParseFloat(balStr, 64)
			if err != nil || balance < 0 {
				fmt.Println("Error: Invalid initial balance!")
				continue
			}

			newAcc, err := account.NewAccount(number, owner, balance)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			accounts = append(accounts, newAcc)

			fmt.Println("\nAccount created successfully!")
			newAcc.Display()

		case "2":
			fmt.Println("\n===== VIEW ACCOUNT =====")
			number := readInput(reader, "Enter Account Number: ")
			idx := findAccountIndex(accounts, number)
			if idx == -1 {
				fmt.Println("Error: Account not found!")
				continue
			}
			accounts[idx].Display()

		case "3":
			fmt.Println("\n===== DEPOSIT =====")
			number := readInput(reader, "Enter Account Number: ")
			idx := findAccountIndex(accounts, number)
			if idx == -1 {
				fmt.Println("Error: Account not found!")
				continue
			}

			amtStr := readInput(reader, "Enter Amount: ")
			amount, err := strconv.ParseFloat(amtStr, 64)
			if err != nil {
				fmt.Println("Error: Invalid amount!")
				continue
			}

			prevBalance := accounts[idx].GetBalance()
			if err := accounts[idx].Deposit(amount); err != nil {
				fmt.Println("Error:", err)
				continue
			}

			fmt.Println("\nDeposit successful!")
			fmt.Printf("Previous Balance: $%.2f\n", prevBalance)
			fmt.Printf("Deposited Amount: $%.2f\n", amount)
			fmt.Printf("Current Balance: $%.2f\n", accounts[idx].GetBalance())

		case "4":
			fmt.Println("\n===== WITHDRAW =====")
			number := readInput(reader, "Enter Account Number: ")
			idx := findAccountIndex(accounts, number)
			if idx == -1 {
				fmt.Println("Error: Account not found!")
				continue
			}

			amtStr := readInput(reader, "Enter Amount: ")
			amount, err := strconv.ParseFloat(amtStr, 64)
			if err != nil {
				fmt.Println("Error: Invalid amount!")
				continue
			}

			prevBalance := accounts[idx].GetBalance()
			if err := accounts[idx].Withdraw(amount); err != nil {
				fmt.Printf("Error: %s!\nCurrent Balance: $%.2f\n", err, accounts[idx].GetBalance())
				continue
			}

			fmt.Println("\nWithdrawal successful!")
			fmt.Printf("Previous Balance: $%.2f\n", prevBalance)
			fmt.Printf("Withdrawn Amount: $%.2f\n", amount)
			fmt.Printf("Current Balance: $%.2f\n", accounts[idx].GetBalance())

		case "5":
			fmt.Println("\n===== CHECK BALANCE =====")
			number := readInput(reader, "Enter Account Number: ")
			idx := findAccountIndex(accounts, number)
			if idx == -1 {
				fmt.Println("Error: Account not found!")
				continue
			}
			fmt.Printf("Current Balance: $%.2f\n", accounts[idx].GetBalance())

		case "6":
			if err := storage.SaveAccounts(accounts); err != nil {
				fmt.Println("Error saving accounts:", err)
			} else {
				fmt.Println("\nAccounts saved successfully!")
				fmt.Println("File: data/accounts.json")
			}

		case "7":
			fmt.Println("Exiting Bank Account System. Goodbye!")
			return

		default:
			fmt.Println("Invalid option. Please select 1–7.")
		}
	}
}
