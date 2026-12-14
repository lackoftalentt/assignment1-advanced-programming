# Assignment 1 – Go Basics

**Student:** Balykbayev Beibarys  
**Group:** SE-2516  
**Course:** Advanced Programming 1

## Project Structure

```text
assignment1/
├── go.mod
├── main.go          # Top-level menu: 1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
├── library/         # Exercise 1 – Library Management System
├── shapes/          # Exercise 2 – Shapes & Interfaces
├── company/         # Exercise 3 – Employee Management System
├── bank/            # Exercise 4 – Bank Account Simulation
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## How to Run

Run the interactive program from the `assignment1/` directory:

```bash
go run .
```

Run static checks and unit tests:

```bash
go vet ./...
go test -v ./...
```

## Sample Sessions

### Exercise 1 – Library Management System

```text
=== Assignment 1: Go Basics ===
1. Library  2. Shapes  3. Company  4. Bank  0. Exit
> 1

=== Library ===
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: Duplicate Book
Author: Author
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 2
ID: B1
Book borrowed.
> 4
No available books.
> 3
ID: B1
Book returned.
> 4
[B1] The Go Programming Language by Donovan
> 0
```

### Exercise 2 – Shapes & Interfaces

```text
=== Assignment 1: Go Basics ===
1. Library  2. Shapes  3. Company  4. Bank  0. Exit
> 2

=== Shapes ===
Rectangle area: 12.00  perimeter: 14.00
Circle    area: 3.14   perimeter: 6.28
Square    area: 4.00   perimeter: 8.00
Triangle  area: 6.00   perimeter: 12.00
```

### Exercise 3 – Employee Management System

```text
=== Assignment 1: Go Basics ===
1. Library  2. Shapes  3. Company  4. Bank  0. Exit
> 3

=== Company ===
1. Add full-time  2. Add part-time  3. List employees  0. Back
> 3
Full-Time | ID: 1 | Name: Amina Nurlybek | Monthly Salary: 450000.00
Part-Time | ID: 2 | Name: Daniyar Serik | Hourly Rate: 3500.00 | Hours: 60.0 | Total Pay: 210000.00
> 1
ID: 1
Name: Duplicate User
Monthly salary: 300000
Error: employee with ID 1 already exists
> 0
```

### Exercise 4 – Bank Account Simulation

```text
=== Assignment 1: Go Basics ===
1. Library  2. Shapes  3. Company  4. Bank  0. Exit
> 4

=== Bank Account (KZ-2516-001 - Beibarys Balykbayev) ===
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 1
Amount to deposit: 0
Error: deposit amount must be greater than 0, got 0.00
> 1
Amount to deposit: 500
Deposited 500.00. New balance: 500.00
> 2
Amount to withdraw: 600
Error: insufficient funds: tried to withdraw 600.00 with balance 500.00
> 2
Amount to withdraw: 150
Withdrew 150.00. New balance: 350.00
> 3
Current balance: 350.00
> 4
1. DEPOSIT      500.00 | Balance: 500.00
2. WITHDRAW     150.00 | Balance: 350.00
> 0
```
