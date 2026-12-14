# Design Decisions & Checkpoint Notes

**Student:** Balykbayev Beibarys  
**Group:** SE-2516

## 1. Why `Library` uses a map and `BankAccount` uses a slice

In `library/library.go`, `Library.Books` is a `map[string]Book` keyed by `Book.ID` because `AddBook`, `BorrowBook`, and `ReturnBook` all rely on fast O(1) lookup by unique ID and immediate duplicate-ID detection. In `bank/bank.go`, `BankAccount.Transactions` is a `[]Transaction` slice because every successful `Deposit` or `Withdraw` appends an event in chronological order, and repeated operations with the same type or amount must all be preserved. If these two collections were swapped, `Library` would need O(n) linear scans over a `[]Book` slice for every duplicate check, borrow, or return. Meanwhile, storing bank transactions in a map would lose chronological order because Go randomizes map iteration, and it would force inventing artificial unique keys to avoid overwriting earlier entries.

## 2. A method that requires a pointer receiver

`(*BankAccount).Deposit(amount float64) error` in `bank/bank.go` must use a pointer receiver because it modifies both `a.Balance` and the `a.Transactions` slice header on the caller's struct. With a value receiver `func (a BankAccount) Deposit(amount float64) error`, Go passes a copy of the `BankAccount` struct, so `a.Balance += amount` and `append(a.Transactions, ...)` only mutate that temporary copy and are discarded when `Deposit` returns. I checked this directly by temporarily changing `Deposit` to a value receiver and running `go test -v ./bank`. `TestDepositUpdatesBalanceAndHistory` immediately failed with `bank_test.go:12: expected balance 100, got 0.00`, and `TestBankAccountValidationAndHistory` failed on the later withdrawal with `insufficient funds: tried to withdraw 150.00 with balance 0.00` because the 500 deposit never persisted.

## 3. How `Company.ListEmployees` handles two employee types in one map

In `company/company.go`, the `Employee` interface declares a single method `GetDetails() string`, and both `FullTimeEmployee` and `PartTimeEmployee` satisfy it implicitly by implementing `GetDetails()`. Because `Company.Employees` has type `map[uint64]Employee`, `AddEmployee` can store values of either concrete struct in the same map without knowing which concrete type was passed. When `(*Company).ListEmployees()` loops over `c.Employees` and calls `emp.GetDetails()`, Go uses dynamic dispatch through each interface value's concrete type descriptor to invoke the matching method. As a result, `ListEmployees()` prints `Full-Time | ID: 1 | Name: Amina Nurlybek | Monthly Salary: 450000.00` for `FullTimeEmployee` and `Part-Time | ID: 2 | Name: Daniyar Serik | Hourly Rate: 3500.00 | Hours: 60.0 | Total Pay: 210000.00` for `PartTimeEmployee` without any type switch or type assertions.

## 4. Change request: list available books in insertion order (design only)

To list available books in the order they were added without giving up fast lookups, I would keep `Books map[string]Book` in `Library` (`library/library.go`) and add an `order []string` slice field initialized with `make([]string, 0)` inside `NewLibrary()`. In `(*Library).AddBook(b Book) error`, after validating the book fields and confirming `b.ID` does not already exist in `l.Books`, I would store `l.Books[b.ID] = b` and append `b.ID` to `l.order`. Then I would update `(*Library).ListAvailableBooks() []Book` to iterate over `l.order` instead of `l.Books`, fetch `book := l.Books[id]`, and append `book` to the returned slice only when `!book.IsBorrowed`. Keeping the map preserves O(1) lookups in `AddBook`, `BorrowBook`, and `ReturnBook`, while `order []string` solves Go's randomized map iteration order deterministically.

## 5. Checkpoint (self-check)

This checkpoint was performed as a **self-check** covering all five reviewer items from Section 4. Checks 1–4 passed: `go run .` started cleanly with `go vet ./...` reporting nothing, `Library.AddBook` rejected duplicate ID `B1` and `Library.BorrowBook` rejected missing ID `B7`, the 3-4-5 `Triangle` printed `area: 6.00` and `perimeter: 12.00`, and `BankAccount` refused both `Deposit(0)` and withdrawing above the balance while recording only successful transactions. For check 5, the clearest name in the code was `ListAvailableBooks` in `library/library.go` because it communicates both the action and filter rule immediately, whereas the least clear names were the terse helpers `sName` in `shapes/shapes.go` and `fmtTx` in `bank/bank.go`. After the self-check, I renamed `sName` to `shapeTypeName` and `fmtTx` to `formatTransaction`, and I added `math.IsNaN`/`math.IsInf` validation in `bank/bank.go` (`NewBankAccount`, `Deposit`, and `Withdraw`) covered by `TestBankAccountRejectsNaNAndInf` in `bank/bank_test.go`.
