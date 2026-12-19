package bank

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type BankAccount struct {
	AccountNumber, HolderName string
	Balance                   float64
	Transactions              []string
}

func NewBankAccount(num, holder string, bal float64) *BankAccount {
	return &BankAccount{AccountNumber: num, HolderName: holder, Balance: bal}
}
func (a *BankAccount) Deposit(amt float64) error {
	if amt <= 0 {
		return errors.New("amount must be greater than 0")
	}
	a.Balance += amt
	a.Transactions = append(a.Transactions, fmt.Sprintf("DEPOSIT +%.2f", amt))
	return nil
}
func (a *BankAccount) Withdraw(amt float64) error {
	if amt <= 0 {
		return errors.New("amount must be greater than 0")
	}
	if amt > a.Balance {
		return errors.New("insufficient funds")
	}
	a.Balance -= amt
	a.Transactions = append(a.Transactions, fmt.Sprintf("WITHDRAW -%.2f", amt))
	return nil
}
func (a *BankAccount) GetBalance() float64 { return a.Balance }
func line(r *bufio.Reader) string          { s, _ := r.ReadString('\n'); return strings.TrimSpace(s) }
func RunMenu(r *bufio.Reader) {
	acc := NewBankAccount("KZ001", "Ali Irzhanov", 0)
	for {
		fmt.Println("\nBank: 1 Deposit 2 Withdraw 3 Balance 4 History 0 Back")
		switch line(r) {
		case "1":
			fmt.Print("Amount: ")
			v, _ := strconv.ParseFloat(line(r), 64)
			if err := acc.Deposit(v); err != nil {
				fmt.Println("Error:", err)
			}
		case "2":
			fmt.Print("Amount: ")
			v, _ := strconv.ParseFloat(line(r), 64)
			if err := acc.Withdraw(v); err != nil {
				fmt.Println("Error:", err)
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			for i, tx := range acc.Transactions {
				fmt.Printf("%d. %s\n", i+1, tx)
			}
		case "0":
			return
		}
	}
}
