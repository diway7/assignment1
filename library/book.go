package library

import (
	"bufio"
	"errors"
	"fmt"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exits := l.books[id]
	if !exits {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	available := make([]Book, 0)
	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}

func (l *Library) CountBorrowed() int {
	count := 0
	for _, book := range l.books {
		if book.IsBorrowed {
			count++
		}
	}
	return count
}

func readLine(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Print(prompt)
	text, err := reader.ReadString('\n')
	if err != nil && len(text) == 0 {
		return "", errors.New("fail")
	}
	return strings.TrimSpace(text), nil
}

func (l *Library) Run(reader *bufio.Reader) {
	for {
		fmt.Println("\nLibrary:")
		fmt.Println("1. Add Book")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List Available")
		fmt.Println("5. Borrowed books")
		fmt.Println("0. Back")

		choice, err := readLine(reader, "> ")
		if err != nil {
			fmt.Println("Error;", err)
			continue
		}
		switch choice {
		case "1":
			id, err := readLine(reader, "ID: ")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			title, err := readLine(reader, "Title: ")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			author, err := readLine(reader, "Author: ")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			err = l.AddBook(Book{
				ID:         id,
				Title:      title,
				Author:     author,
				IsBorrowed: false,
			})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			id, err := readLine(reader, "ID: ")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			if err := l.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			id, err := readLine(reader, "ID: ")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			if err := l.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			books := l.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
				continue
			}
			for _, b := range books {
				fmt.Printf("[%s] %s — %s\n", b.ID, b.Title, b.Author)
			}
		case "5":
			fmt.Printf("Borrowed books: %d\n", l.CountBorrowed())
		case "0":
			return

		default:
			fmt.Println("Unknown option. Please choose from 0 to 4.")
		}
	}
}
