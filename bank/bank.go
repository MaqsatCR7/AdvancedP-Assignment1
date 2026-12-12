package bank

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// structure
type BankAcc struct {
	AccountNumber   string
	Balance         float64
	HoldName        string
	TransactionDate []string
}

// add money (always sum need to be more 0)
func (b *BankAcc) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than zero")
	}
	b.Balance += amount
	b.TransactionDate = append(b.TransactionDate, fmt.Sprintf("Deposit: +%.2f", amount))
	return nil
}

// take out money(Withdraw)
func (b *BankAcc) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than zero")
	}
	if b.Balance < amount {
		return errors.New("impossible balance")
	}
	b.Balance -= amount
	b.TransactionDate = append(b.TransactionDate, fmt.Sprintf("Withdraw: -%.2f", amount))
	return nil
}

// get balance
func (b *BankAcc) GetBalance() float64 {
	return b.Balance
}

// finally we have last mission print all information use our functions
// okey first console menu
func RunMenu() {
	acc := &BankAcc{
		AccountNumber: "6767676767676767676666677777",
		HoldName:      "Ziruza",
		Balance:       0,
	}
	scanner := bufio.NewScanner(os.Stdin)
	for { //endless loop
		fmt.Println("\nBank account:")
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. Transaction History 0. Back")
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		choice := strings.TrimSpace(scanner.Text())
		switch choice {
		case "1":
			fmt.Print("Amount: ")
			scanner.Scan()
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("invalid amount")
				continue
			}
			if err := acc.Deposit(amount); err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Deposit successful")
			}
		case "2":
			fmt.Print("Amount: ")
			scanner.Scan()
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("invalid amount")
				continue
			}
			if err := acc.Withdraw(amount); err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Withdrawal successful")
			}
		case "3":
			fmt.Printf("Current balance: %.2f\n", acc.GetBalance())
		case "4":
			if len(acc.TransactionDate) == 0 {
				fmt.Println("No transaction history")
			} else {
				for i, tx := range acc.TransactionDate {
					fmt.Printf("%d. %s\n", i+1, tx)
				}
			}
		case "0":
			return
		default:
			fmt.Println("Invalid option")
		}
	}
}
