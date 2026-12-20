package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func readBankLine(reader *bufio.Reader) string {
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func Run(reader *bufio.Reader) {
	account := NewBankAccount("1001", "Student", 1000)

	for {
		fmt.Println("Bank Account")
		fmt.Println("Account:", account.AccountNumber)
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		choice, err := strconv.Atoi(readBankLine(reader))
		if err != nil {
			fmt.Println("Invalid choice")
			continue
		}

		switch choice {
		case 1:
			fmt.Print("Amount: ")
			amount, err := strconv.ParseFloat(readBankLine(reader), 64)
			if err != nil {
				fmt.Println("Invalid amount")
				continue
			}

			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}

		case 2:
			fmt.Print("Amount: ")
			amount, err := strconv.ParseFloat(readBankLine(reader), 64)
			if err != nil {
				fmt.Println("Invalid amount")
				continue
			}

			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful.")
			}

		case 3:
			fmt.Printf("Current balance: %.2f\n",
				account.GetBalance())

		case 4:
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions.")
			}

			for _, transaction := range account.Transactions {
				fmt.Printf("%s: %.2f\n",
					transaction.Type, transaction.Amount)
			}

		case 0:
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}
