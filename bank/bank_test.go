package bank

import (
	"math"
	"testing"
)

func TestDepositUpdatesBalanceAndHistory(t *testing.T) {
	acc := NewBankAccount("KZ-2516-001", "Beibarys Balykbayev", 0)

	if err := acc.Deposit(100); err != nil {
		t.Fatalf("expected nil error on valid deposit, got %v", err)
	}
	if got := acc.GetBalance(); got != 100 {
		t.Fatalf("expected balance 100, got %.2f", got)
	}
	if len(acc.Transactions) != 1 {
		t.Fatalf("expected 1 transaction recorded, got %d", len(acc.Transactions))
	}
	if acc.Transactions[0].Type != "DEPOSIT" || acc.Transactions[0].Amount != 100 {
		t.Fatalf("unexpected transaction entry: %+v", acc.Transactions[0])
	}
}

func TestBankAccountValidationAndHistory(t *testing.T) {
	acc := NewBankAccount("KZ-2516-001", "Beibarys Balykbayev", 0)

	// Zero and negative deposits must be refused without recording transactions.
	if err := acc.Deposit(0); err == nil {
		t.Fatalf("expected error depositing 0")
	}
	if err := acc.Deposit(-50); err == nil {
		t.Fatalf("expected error depositing negative amount")
	}

	// Withdraw above balance or <= 0 must be refused.
	if err := acc.Withdraw(10); err == nil {
		t.Fatalf("expected error withdrawing above balance")
	}
	if err := acc.Withdraw(0); err == nil {
		t.Fatalf("expected error withdrawing 0")
	}
	if err := acc.Withdraw(-5); err == nil {
		t.Fatalf("expected error withdrawing negative amount")
	}
	if len(acc.Transactions) != 0 {
		t.Fatalf("expected 0 transactions after failed operations, got %d", len(acc.Transactions))
	}

	// Valid deposit then valid withdrawal.
	if err := acc.Deposit(500); err != nil {
		t.Fatalf("unexpected deposit error: %v", err)
	}
	if err := acc.Withdraw(600); err == nil {
		t.Fatalf("expected error withdrawing 600 with balance 500")
	}
	if err := acc.Withdraw(150); err != nil {
		t.Fatalf("unexpected withdraw error: %v", err)
	}

	if got := acc.GetBalance(); got != 350 {
		t.Fatalf("expected balance 350, got %.2f", got)
	}
	if len(acc.Transactions) != 2 {
		t.Fatalf("expected 2 successful transactions, got %d", len(acc.Transactions))
	}
}

func TestBankAccountRejectsNaNAndInf(t *testing.T) {
	acc := NewBankAccount("KZ-2516-001", "Beibarys Balykbayev", 100)

	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if err := acc.Deposit(bad); err == nil {
			t.Errorf("expected Deposit(%v) to fail", bad)
		}
		if err := acc.Withdraw(bad); err == nil {
			t.Errorf("expected Withdraw(%v) to fail", bad)
		}
	}

	if got := acc.GetBalance(); got != 100 {
		t.Fatalf("expected balance to stay 100, got %.2f", got)
	}
	if len(acc.Transactions) != 0 {
		t.Fatalf("expected 0 recorded transactions, got %d", len(acc.Transactions))
	}
}
