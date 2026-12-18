package bank

import (
	"bufio"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Transaction struct {
	Type          string
	Amount        float64
	BalanceAfter float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		HolderName:    holder,
		Transactions:  make([]Transaction, 0),
	}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return fmt.Errorf("deposit amount must be greater than 0 and finite")
	}
	if math.IsInf(a.Balance+amount, 0) {
		return fmt.Errorf("deposit would exceed maximum balance")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{
		Type:         "Deposit",
		Amount:       amount,
		BalanceAfter: a.Balance,
	})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return fmt.Errorf("withdrawal amount must be greater than 0 and finite")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient balance")
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{
		Type:         "Withdrawal",
		Amount:       amount,
		BalanceAfter: a.Balance,
	})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) PrintTransactionHistory() {
	if len(a.Transactions) == 0 {
		fmt.Println("No transactions.")
		return
	}
	for _, transaction := range a.Transactions {
		fmt.Printf("%s: %.2f | Balance: %.2f\n", transaction.Type, transaction.Amount, transaction.BalanceAfter)
	}
}

func (a *BankAccount) Run(scanner *bufio.Scanner) {
	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		choice := strings.TrimSpace(scanner.Text())
		switch choice {
		case "1", "2":
			fmt.Print("Amount: ")
			if !scanner.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error: invalid amount")
				continue
			}
			if choice == "1" {
				err = a.Deposit(amount)
			} else {
				err = a.Withdraw(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Success. Balance: %.2f\n", a.GetBalance())
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", a.GetBalance())
		case "4":
			a.PrintTransactionHistory()
		case "0":
			return
		default:
			fmt.Println("Invalid option")
		}
	}
}
