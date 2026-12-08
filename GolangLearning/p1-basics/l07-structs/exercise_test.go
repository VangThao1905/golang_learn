package structs

import "testing"

func TestAccount(t *testing.T) {
	a := NewAccount("An")
	if !a.Deposit(100) || a.Deposit(-1) {
		t.Error("Deposit sai")
	}
	if !a.Withdraw(30) || a.Withdraw(1000) || a.Withdraw(0) {
		t.Error("Withdraw sai")
	}
	if a.Balance() != 70 || a.Owner != "An" {
		t.Errorf("balance=%d", a.Balance())
	}
}
