package main

import (
	"fmt"
	"errors"
)

type BankAccount struct {
	balance int
}

func (b *BankAccount) Deposit(amount int) {
	b.balance += amount
}

func (b *BankAccount) Withdraw(amount int) error {
	if amount > b.balance {
		return errors.New("balance is too little, get your bread up")
	}
	b.balance -= amount
	return nil
}

func (b *BankAccount) Balance() int {
	return b.balance
}

func main() {
	b := BankAccount{}
	b.Deposit(100)
	err := b.Withdraw(30)
	if err != nil {
		fmt.Println("Error:", err)
	}
	err = b.Withdraw(500)
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println("Balance:", b.Balance())
}