package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/lackoftalentt/assignment1/bank"
	"github.com/lackoftalentt/assignment1/company"
	"github.com/lackoftalentt/assignment1/library"
	"github.com/lackoftalentt/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	lib := library.NewLibrary()
	comp := newDemoCompany()
	account := bank.NewBankAccount("KZ-2516-001", "Beibarys Balykbayev", 0)

	for {
		fmt.Println("\n=== Assignment 1: Go Basics ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")

		if !scanner.Scan() {
			fmt.Println("\nGoodbye!")
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			lib.RunMenu(scanner)
		case "2":
			shapes.RunDemo()
		case "3":
			comp.RunMenu(scanner)
		case "4":
			account.RunMenu(scanner)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option. Choose 1, 2, 3, 4, or 0.")
		}
	}
}

func newDemoCompany() *company.Company {
	comp := company.NewCompany()
	_ = comp.AddEmployee(1, company.FullTimeEmployee{
		ID:            1,
		Name:          "Amina Nurlybek",
		MonthlySalary: 450000,
	})
	_ = comp.AddEmployee(2, company.PartTimeEmployee{
		ID:          2,
		Name:        "Daniyar Serik",
		HourlyRate:  3500,
		HoursWorked: 60,
	})
	return comp
}
