package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// RunMenu starts the interactive console menu loop for the bank account.
func (a *BankAccount) RunMenu(scanner *bufio.Scanner) {
	fmt.Printf("\n=== Bank Account (%s - %s) ===\n", a.AccountNumber, a.HolderName)
	fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			amount, ok := readAmount(scanner, "Amount to deposit: ")
			if !ok {
				continue
			}
			if err := a.Deposit(amount); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Deposited %.2f. New balance: %.2f\n", amount, a.GetBalance())
			}

		case "2":
			amount, ok := readAmount(scanner, "Amount to withdraw: ")
			if !ok {
				continue
			}
			if err := a.Withdraw(amount); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Withdrew %.2f. New balance: %.2f\n", amount, a.GetBalance())
			}

		case "3":
			fmt.Printf("Current balance: %.2f\n", a.GetBalance())

		case "4":
			if len(a.Transactions) == 0 {
				fmt.Println("No transactions yet.")
				continue
			}
			for i, tx := range a.Transactions {
				fmt.Printf("%d. %s\n", i+1, formatTransaction(tx))
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option. Choose 1, 2, 3, 4, or 0.")
		}
	}
}

func readAmount(scanner *bufio.Scanner, prompt string) (float64, bool) {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return 0, false
	}
	amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
	if err != nil {
		fmt.Println("Error: please enter a valid number")
		return 0, false
	}
	return amount, true
}
