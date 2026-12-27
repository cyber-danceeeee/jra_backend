package wallet

import (
	"errors"
	"testing"
)

func TestNextBalance(t *testing.T) {
	credit, err := nextBalance(300, Movement{Direction: "credit", AmountYen: 200})
	if err != nil || credit != 500 {
		t.Fatalf("credit = %d, %v", credit, err)
	}
	debit, err := nextBalance(credit, Movement{Direction: "debit", AmountYen: 400})
	if err != nil || debit != 100 {
		t.Fatalf("debit = %d, %v", debit, err)
	}
	_, err = nextBalance(debit, Movement{Direction: "debit", AmountYen: 200})
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("expected insufficient funds, got %v", err)
	}
}
