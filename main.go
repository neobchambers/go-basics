package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/neobchambers/assignment1/bank"
	"github.com/neobchambers/assignment1/company"
	"github.com/neobchambers/assignment1/library"
	"github.com/neobchambers/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("Assignemnt 1")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Choose exercise: ")

		choice, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Input error:", err)
			return
		}

		switch strings.TrimSpace(choice) {
		case "1":
			library.Run(reader)

		case "2":
			shapes.Run()

		case "3":
			company.Run(reader)

		case "4":
			bank.Run(reader)

		case "0":
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid choice. Try again.")
		}
	}
}
