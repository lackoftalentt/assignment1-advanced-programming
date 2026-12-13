package library

import (
	"fmt"
	"strings"
)

// Book represents a single book in the library collection.
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// Library stores books keyed by their unique ID.
type Library struct {
	Books map[string]Book
}

// NewLibrary creates and initializes an empty Library.
func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

// AddBook adds a new book to the library.
// It returns an error if the ID, title, or author is empty, or if a book with the same ID already exists.
func (l *Library) AddBook(b Book) error {
	b.ID = strings.TrimSpace(b.ID)
	b.Title = strings.TrimSpace(b.Title)
	b.Author = strings.TrimSpace(b.Author)

	if b.ID == "" {
		return fmt.Errorf("book ID cannot be empty")
	}
	if b.Title == "" {
		return fmt.Errorf("book title cannot be empty")
	}
	if b.Author == "" {
		return fmt.Errorf("book author cannot be empty")
	}
	if _, exists := l.Books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}

	b.IsBorrowed = false
	l.Books[b.ID] = b
	return nil
}

// BorrowBook marks an existing available book as borrowed.
// It returns an error if the book does not exist or is already borrowed.
func (l *Library) BorrowBook(id string) error {
	id = strings.TrimSpace(id)
	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}

	book.IsBorrowed = true
	l.Books[id] = book
	return nil
}

// ReturnBook marks a borrowed book as returned.
// It returns an error if the book does not exist or is not currently borrowed.
func (l *Library) ReturnBook(id string) error {
	id = strings.TrimSpace(id)
	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}

	book.IsBorrowed = false
	l.Books[id] = book
	return nil
}

// ListAvailableBooks returns a slice containing only books that are not borrowed.
func (l *Library) ListAvailableBooks() []Book {
	available := make([]Book, 0, len(l.Books))
	for _, book := range l.Books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}
