package pointers

import (
	"errors"
	"fmt"
)

type Bitcoin int

type Wallet struct {
	balance Bitcoin
}

// Deposit a specified amount of Bitcoin
func (w *Wallet) Deposit(amount Bitcoin) {
	w.balance += amount
}

// Check the amount of bitcoin available in wallet
func (w *Wallet) Balance() Bitcoin {
	return w.balance
}

// Throw an error when there's an insufficient balance being withdrawn
var ErrInsufficientFunds = errors.New("cannot withdraw, insufficient funds")

// Withdraw a specified amount of Bitcoin
func (w *Wallet) Withdraw(amount Bitcoin) error {
	if amount > w.balance {
		return ErrInsufficientFunds
	}

	w.balance -= amount
	return nil
}

type Stringer interface {
	String() string
}

func (b Bitcoin) String() string {
	return fmt.Sprintf("%d BTC", b)
}
