package library

import "testing"

func TestLibraryAddBorrowReturnAndList(t *testing.T) {
	lib := NewLibrary()

	book1 := Book{ID: "B1", Title: "The Go Programming Language", Author: "Donovan"}
	book2 := Book{ID: "B2", Title: "Concurrency in Go", Author: "Katherine Cox-Buday"}

	if err := lib.AddBook(book1); err != nil {
		t.Fatalf("expected nil error adding B1, got %v", err)
	}
	if err := lib.AddBook(book2); err != nil {
		t.Fatalf("expected nil error adding B2, got %v", err)
	}

	// Duplicate ID must fail.
	if err := lib.AddBook(book1); err == nil {
		t.Fatalf("expected error adding duplicate book ID B1, got nil")
	}

	// Borrowing missing book must fail.
	if err := lib.BorrowBook("B7"); err == nil {
		t.Fatalf("expected error borrowing missing book B7, got nil")
	}

	// Borrow B1, then borrowing again must fail.
	if err := lib.BorrowBook("B1"); err != nil {
		t.Fatalf("expected nil error borrowing B1, got %v", err)
	}
	if err := lib.BorrowBook("B1"); err == nil {
		t.Fatalf("expected error borrowing already borrowed book B1, got nil")
	}

	// Only B2 should be listed as available.
	available := lib.ListAvailableBooks()
	if len(available) != 1 || available[0].ID != "B2" {
		t.Fatalf("expected only B2 available, got %+v", available)
	}

	// Returning an unborrowed book must fail.
	if err := lib.ReturnBook("B2"); err == nil {
		t.Fatalf("expected error returning unborrowed book B2, got nil")
	}

	// Returning a missing book must fail.
	if err := lib.ReturnBook("B9"); err == nil {
		t.Fatalf("expected error returning missing book B9, got nil")
	}

	// Return B1 and verify both books are available again.
	if err := lib.ReturnBook("B1"); err != nil {
		t.Fatalf("expected nil error returning B1, got %v", err)
	}
	if got := len(lib.ListAvailableBooks()); got != 2 {
		t.Fatalf("expected 2 available books after return, got %d", got)
	}
}

func TestAddBookEmptyFields(t *testing.T) {
	lib := NewLibrary()
	if err := lib.AddBook(Book{ID: "", Title: "Title", Author: "Author"}); err == nil {
		t.Fatalf("expected error for empty book ID")
	}
	if err := lib.AddBook(Book{ID: "B1", Title: "   ", Author: "Author"}); err == nil {
		t.Fatalf("expected error for empty title")
	}
	if err := lib.AddBook(Book{ID: "B1", Title: "Title", Author: ""}); err == nil {
		t.Fatalf("expected error for empty author")
	}
}
