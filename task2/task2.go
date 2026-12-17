package main

import "fmt"

type Book struct {
	ID        int
	Title     string
	Year      int
	Available bool
}

func Filter(books []Book, keep func(Book) bool) []Book {
	filtered := make([]Book, 0)
	for _, book := range books {
		if keep(book) {
			filtered = append(filtered, book)
		}
	}
	return filtered
}

func Paginate(books []Book, page, size int) ([]Book, int, error) {
	if page < 1 || size < 1 {
		return nil, 0, fmt.Errorf("page and size must be positive, got page=%d size=%d", page, size)
	}

	totalPages := len(books) / size
	if totalPages == 0 || len(books)%size != 0 {
		totalPages++
	}
	if page > totalPages {
		return nil, totalPages, fmt.Errorf("page %d out of range 1-%d", page, totalPages)
	}

	lo := (page - 1) * size
	hi := lo + min(size, len(books)-lo)
	// The third index caps capacity at hi-lo, so appending a book allocates
	// a new backing array and preserves the next book in the original slice.
	return books[lo:hi:hi], totalPages, nil
}

func RemoveByID(books []Book, id int) ([]Book, bool) {
	for index, book := range books {
		if book.ID == id {
			result := make([]Book, len(books)-1)
			copy(result, books[:index])
			copy(result[index:], books[index+1:])
			return result, true
		}
	}
	result := make([]Book, len(books))
	copy(result, books)
	return result, false
}

func InsertAt(books []Book, i int, b Book) ([]Book, error) {
	if i < 0 || i > len(books) {
		return nil, fmt.Errorf("index %d out of range 0-%d", i, len(books))
	}
	result := make([]Book, len(books)+1)
	copy(result, books[:i])
	result[i] = b
	copy(result[i+1:], books[i:])
	return result, nil
}

func bookIDs(books []Book) []int {
	ids := make([]int, len(books))
	for index, book := range books {
		ids[index] = book.ID
	}
	return ids
}

func main() {
	books := []Book{
		{1, "The Gopher's Handbook", 2026, true},
		{2, "Concurrency in Practice", 2019, false},
		{3, "Web Apps with Gin", 2024, true},
		{4, "Databases for Gophers", 2021, true},
		{5, "Testing in Go", 2018, true},
		{6, "Clean Go Code", 2023, false},
		{7, "Go Patterns", 2025, true},
	}

	available := Filter(books, func(book Book) bool {
		return book.Available && book.Year >= 2020
	})
	fmt.Printf("available since 2020: %v\n", bookIDs(available))

	firstPage, totalPages, _ := Paginate(books, 1, 3)
	for page := 1; page <= totalPages; page++ {
		items, _, _ := Paginate(books, page, 3)
		fmt.Printf("page %d/%d: %v\n", page, totalPages, bookIDs(items))
	}
	if _, _, err := Paginate(books, 4, 3); err != nil {
		fmt.Printf("error: %v\n", err)
	}
	if _, _, err := Paginate(books, 1, 0); err != nil {
		fmt.Printf("error: %v\n", err)
	}

	firstPage = append(firstPage, Book{ID: 99})
	fmt.Printf("after append to page 1, books[3].ID = %d | page: %v\n", books[3].ID, bookIDs(firstPage))

	removed, found := RemoveByID(books, 4)
	fmt.Printf("remove 4: %v %t | original: %v\n", bookIDs(removed), found, bookIDs(books))
	_, found = RemoveByID(books, 42)
	fmt.Printf("remove 42 found: %t\n", found)

	inserted, _ := InsertAt(books, 0, Book{ID: 8})
	fmt.Printf("insert at 0: %v\n", bookIDs(inserted))
	if _, err := InsertAt(books, 9, Book{ID: 8}); err != nil {
		fmt.Printf("error: %v\n", err)
	}
}
