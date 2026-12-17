package catalog

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

var ErrNotFound = errors.New("book not found")

type Book struct {
	ID        int
	Title     string
	Author    string
	Year      int
	Tags      []string
	Available bool
}

type Store interface {
	Add(b Book) (int, error)
	Get(id int) (Book, error)
	List() []Book
	Update(b Book) error
	Delete(id int) error
}

type MemoryStore struct {
	books  map[int]Book
	nextID int
}

var _ Store = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{books: make(map[int]Book), nextID: 1}
}

func (s *MemoryStore) Add(b Book) (int, error) {
	const minYear, maxYear = 1450, 2026
	switch {
	case b.Title == "":
		return 0, errors.New("add: title must not be empty")
	case b.Author == "":
		return 0, errors.New("add: author must not be empty")
	case b.Year < minYear || b.Year > maxYear:
		return 0, fmt.Errorf("add: year must be between %d and %d", minYear, maxYear)
	}

	b.ID = s.nextID
	b.Available = true
	b.Tags = slices.Clone(b.Tags)
	s.books[b.ID] = b
	s.nextID++
	return b.ID, nil
}

func (s *MemoryStore) Get(id int) (Book, error) {
	b, ok := s.books[id]
	if !ok {
		return Book{}, fmt.Errorf("get %d: %w", id, ErrNotFound)
	}
	b.Tags = slices.Clone(b.Tags)
	return b, nil
}

func (s *MemoryStore) List() []Book {
	books := make([]Book, 0, len(s.books))
	for _, b := range s.books {
		b.Tags = slices.Clone(b.Tags)
		books = append(books, b)
	}
	slices.SortFunc(books, func(a, b Book) int {
		return a.ID - b.ID
	})
	return books
}

func (s *MemoryStore) Update(b Book) error {
	if _, ok := s.books[b.ID]; !ok {
		return fmt.Errorf("update %d: %w", b.ID, ErrNotFound)
	}
	b.Tags = slices.Clone(b.Tags)
	s.books[b.ID] = b
	return nil
}

func (s *MemoryStore) Delete(id int) error {
	if _, ok := s.books[id]; !ok {
		return fmt.Errorf("delete %d: %w", id, ErrNotFound)
	}
	delete(s.books, id)
	return nil
}

func Search(s Store, query string) []Book {
	query = strings.ToLower(query)
	var matches []Book
	for _, b := range s.List() {
		if strings.Contains(strings.ToLower(b.Title), query) || strings.Contains(strings.ToLower(b.Author), query) {
			matches = append(matches, b)
		}
	}
	return matches
}

func TagIndex(s Store) map[string][]int {
	index := make(map[string][]int)
	for _, b := range s.List() {
		for _, tag := range b.Tags {
			index[tag] = append(index[tag], b.ID)
		}
	}
	return index
}

func Borrow(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("borrow: %w", err)
	}
	if !b.Available {
		return fmt.Errorf("borrow: book %d is already borrowed", id)
	}
	b.Available = false
	if err := s.Update(b); err != nil {
		return fmt.Errorf("borrow: %w", err)
	}
	return nil
}

func Return(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("return: %w", err)
	}
	if b.Available {
		return fmt.Errorf("return: book %d is already available", id)
	}
	b.Available = true
	if err := s.Update(b); err != nil {
		return fmt.Errorf("return: %w", err)
	}
	return nil
}
