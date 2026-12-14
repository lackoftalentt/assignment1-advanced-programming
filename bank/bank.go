package bank

import "fmt"

// Transaction records a single completed deposit or withdrawal operation.
type Transaction struct {
	Type         string
	Amount       float64
	BalanceAfter float64
}

// BankAccount models a single bank account with balance and transaction history.
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

// NewBankAccount creates a new BankAccount with the given account number, holder name, and initial balance.
func NewBankAccount(accountNumber, holderName string, initialBalance float64) *BankAccount {
	if initialBalance < 0 {
		initialBalance = 0
	}
	return &BankAccount{
		AccountNumber: accountNumber,
		HolderName:    holderName,
		Balance:       initialBalance,
		Transactions:  make([]Transaction, 0),
	}
}

// Deposit adds a positive amount to the account balance and records the transaction.
func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0, got %.2f", amount)
	}

	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{
		Type:         "DEPOSIT",
		Amount:       amount,
		BalanceAfter: a.Balance,
	})
	return nil
}

// Withdraw subtracts a positive amount from the account balance if sufficient funds exist
// and records the transaction.
func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0, got %.2f", amount)
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: tried to withdraw %.2f with balance %.2f", amount, a.Balance)
	}

	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{
		Type:         "WITHDRAW",
		Amount:       amount,
		BalanceAfter: a.Balance,
	})
	return nil
}

// GetBalance returns the current balance of the account.
func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func fmtTx(tx Transaction) string {
	return fmt.Sprintf("%-8s %10.2f | Balance: %.2f", tx.Type, tx.Amount, tx.BalanceAfter)
}
