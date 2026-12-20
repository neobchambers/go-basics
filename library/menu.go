package library

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func readLine(reader *bufio.Reader) string {
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func Run(reader *bufio.Reader) {
	lib := NewLibrary()

	for {
		fmt.Println(" Library ")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		choice, err := strconv.Atoi(readLine(reader))
		if err != nil {
			fmt.Println("Invalid choice")
			continue
		}

		switch choice {
		case 1:
			fmt.Print("ID: ")
			id := readLine(reader)

			fmt.Print("Title: ")
			title := readLine(reader)

			fmt.Print("Author: ")
			author := readLine(reader)

			err := lib.AddBook(Book{
				ID:     id,
				Title:  title,
				Author: author,
			})

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}

		case 2:
			fmt.Print("Book ID: ")
			id := readLine(reader)

			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case 3:
			fmt.Print("Book ID: ")
			id := readLine(reader)

			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}

		case 4:
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books.")
			}

			for _, book := range books {
				fmt.Printf("%s | %s | %s\n",
					book.ID, book.Title, book.Author)
			}

		case 0:
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}
