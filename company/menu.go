package company

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// RunMenu starts the interactive console menu loop for managing company employees.
func (c *Company) RunMenu(scanner *bufio.Scanner) {
	fmt.Println("\n=== Company ===")
	fmt.Println("1. Add full-time  2. Add part-time  3. List employees  0. Back")

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			id, ok := readUint64(scanner, "ID: ")
			if !ok {
				continue
			}
			name, ok := readNonEmptyString(scanner, "Name: ")
			if !ok {
				continue
			}
			salary, ok := readNonNegativeFloat(scanner, "Monthly salary: ")
			if !ok {
				continue
			}

			emp := FullTimeEmployee{
				ID:            id,
				Name:          name,
				MonthlySalary: salary,
			}
			if err := c.AddEmployee(id, emp); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Full-time employee added.")
			}

		case "2":
			id, ok := readUint64(scanner, "ID: ")
			if !ok {
				continue
			}
			name, ok := readNonEmptyString(scanner, "Name: ")
			if !ok {
				continue
			}
			rate, ok := readNonNegativeFloat(scanner, "Hourly rate: ")
			if !ok {
				continue
			}
			hours, ok := readNonNegativeFloat(scanner, "Hours worked: ")
			if !ok {
				continue
			}

			emp := PartTimeEmployee{
				ID:          id,
				Name:        name,
				HourlyRate:  rate,
				HoursWorked: hours,
			}
			if err := c.AddEmployee(id, emp); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Part-time employee added.")
			}

		case "3":
			c.ListEmployees()

		case "0":
			return

		default:
			fmt.Println("Invalid option. Choose 1, 2, 3, or 0.")
		}
	}
}

func readUint64(scanner *bufio.Scanner, prompt string) (uint64, bool) {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return 0, false
	}
	val, err := strconv.ParseUint(strings.TrimSpace(scanner.Text()), 10, 64)
	if err != nil {
		fmt.Println("Error: please enter a valid non-negative integer ID")
		return 0, false
	}
	return val, true
}

func readNonEmptyString(scanner *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return "", false
	}
	text := strings.TrimSpace(scanner.Text())
	if text == "" {
		fmt.Println("Error: value cannot be empty")
		return "", false
	}
	return text, true
}

func readNonNegativeFloat(scanner *bufio.Scanner, prompt string) (float64, bool) {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return 0, false
	}
	val, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
	if err != nil || val < 0 {
		fmt.Println("Error: please enter a valid non-negative number")
		return 0, false
	}
	return val, true
}
