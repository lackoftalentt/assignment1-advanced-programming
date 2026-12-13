package library

import (
	"bufio"
	"fmt"
	"strings"
)

// RunMenu starts the interactive console menu loop for the library.
func (l *Library) RunMenu(scanner *bufio.Scanner) {
	fmt.Println("\n=== Library ===")
	fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())

			fmt.Print("Title: ")
			if !scanner.Scan() {
				return
			}
			title := strings.TrimSpace(scanner.Text())

			fmt.Print("Author: ")
			if !scanner.Scan() {
				return
			}
			author := strings.TrimSpace(scanner.Text())

			err := l.AddBook(Book{
				ID:     id,
				Title:  title,
				Author: author,
			})
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())
			if err := l.BorrowBook(id); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())
			if err := l.ReturnBook(id); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			available := l.ListAvailableBooks()
			if len(available) == 0 {
				fmt.Println("No available books.")
				continue
			}
			for _, book := range available {
				fmt.Printf("[%s] %s by %s\n", book.ID, book.Title, book.Author)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option. Choose 1, 2, 3, 4, or 0.")
		}
	}
}
