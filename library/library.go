package library

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	Publisher  string
	IsBorrowed bool
}

// structure library
type Library struct {
	books map[string]Book
}

// constructor new library
func NewLibrary() *Library {
	return &Library{books: make(map[string]Book)}
}

// add book
func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

// borrow book
func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s is not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

// return back book
func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s is not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s was not borrowed", id)
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

// available books
func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}

// console menu
func RunMenu() {
	lib := NewLibrary()
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\nLibrary")
		fmt.Println("1. Add Book 2. Borrow Book 3. Return Book 4. List available books 0. Back")
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		choice := strings.TrimSpace(scanner.Text())
		switch choice {
		case "1":
			fmt.Print("ID: ")
			scanner.Scan()
			id := strings.TrimSpace(scanner.Text())

			fmt.Print("Title: ")
			scanner.Scan()
			title := strings.TrimSpace(scanner.Text())

			fmt.Print("Author: ")
			scanner.Scan()
			author := strings.TrimSpace(scanner.Text())

			fmt.Print("Publisher: ")
			scanner.Scan()
			publisher := strings.TrimSpace(scanner.Text())

			if err := lib.AddBook(Book{ID: id, Title: title, Author: author, Publisher: publisher}); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added successfully")
			}
		case "2":
			fmt.Print("ID: ")
			scanner.Scan()
			id := strings.TrimSpace(scanner.Text())

			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed successfully")
			}
		case "3":
			fmt.Print("ID: ")
			scanner.Scan()
			id := strings.TrimSpace(scanner.Text())

			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned successfully")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books")
			} else {
				for _, b := range books {
					fmt.Printf("[%s] %s by %s (%s)\n", b.ID, b.Title, b.Author, b.Publisher)
				}
			}
		case "0":
			return
		default:
			fmt.Println("Invalid option")
		}
	}
}
