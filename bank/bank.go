package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []string
}

func NewBankAccount(accountNumber, holderName string) *BankAccount {
	return &BankAccount{
		AccountNumber: accountNumber,
		HolderName:    holderName,
		Balance:       0,
		transactions:  make([]string, 0),
	}
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}
	b.Balance += amount
	b.transactions = append(b.transactions, fmt.Sprintf("Deposit: +%.2f (Balance: %.2f)", amount, b.Balance))
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}
	if amount > b.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f, requested %.2f", b.Balance, amount)
	}
	b.Balance -= amount
	b.transactions = append(b.transactions, fmt.Sprintf("Withdraw: -%.2f (Balance: %.2f)", amount, b.Balance))
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

func (b *BankAccount) Transactions() []string {
	return b.transactions
}

func readFloat(reader *bufio.Reader, prompt string) (float64, error) {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return 0, fmt.Errorf("failed to read input")
	}
	val, err := strconv.ParseFloat(strings.TrimSpace(line), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number")
	}
	return val, nil
}

func (b *BankAccount) Run(reader *bufio.Reader) {
	for {
		fmt.Println("\nBank Account")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")
		fmt.Print("> ")

		choice, err := reader.ReadString('\n')
		if err != nil && len(choice) == 0 {
			fmt.Println("Error reading input.")
			continue
		}

		switch strings.TrimSpace(choice) {
		case "1":
			amount, err := readFloat(reader, "Amount to deposit: ")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			if err := b.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}

		case "2":
			amount, err := readFloat(reader, "Amount to withdraw: ")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			if err := b.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful.")
			}

		case "3":
			fmt.Printf("Current balance: %.2f\n", b.GetBalance())

		case "4":
			if len(b.transactions) == 0 {
				fmt.Println("No transactions yet.")
				continue
			}
			for i, t := range b.transactions {
				fmt.Printf("%d. %s\n", i+1, t)
			}

		case "0":
			return

		default:
			fmt.Println("Unknown option. Please choose from 0 to 4.")
		}
	}
}
