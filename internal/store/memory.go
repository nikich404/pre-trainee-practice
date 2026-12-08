package store

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
)

type order struct {
	ID         int
	CustomerID int
	Items      []ItemInput
}

type Memory struct {
	mu         sync.Mutex
	books      map[int]Book
	customers  map[int]bool
	orders     map[int]order
	nextBookID int
	nextOrdID  int
}

func NewMemory() *Memory {
	m := &Memory{
		books:     make(map[int]Book),
		customers: make(map[int]bool),
		orders:    make(map[int]order),
	}

	seed := []Book{
		{1, 1, "1984", 1949, "fiction", 1250, 10},
		{2, 1, "Animal Farm", 1945, "fiction", 900, 5},
		{3, 2, "Pride and Prejudice", 1813, "fiction", 1100, 8},
		{4, 2, "Emma", 1815, "fiction", 1000, 4},
		{5, 3, "The Hobbit", 1937, "fantasy", 1500, 20},
		{6, 3, "The Lord of the Rings", 1954, "fantasy", 2500, 7},
		{7, 4, "Murder on the Orient Express", 1934, "mystery", 850, 12},
		{8, 4, "And Then There Were None", 1939, "mystery", 800, 6},
	}

	for _, b := range seed {
		m.books[b.ID] = b
	}

	for id := 1; id <= 5; id++ {
		m.customers[id] = true
	}

	m.nextBookID = 9
	m.nextOrdID = 1
	return m
}

func (m *Memory) Get(ctx context.Context, id int) (Book, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	b, ok := m.books[id]
	if !ok {
		return Book{}, ErrNotFound

	}
	return b, nil
}

func (m *Memory) List(ctx context.Context, genre string, limit, offset int) ([]Book, int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	out := make([]Book, 0)
	for _, b := range m.books {
		if genre == "" || strings.EqualFold(b.Genre, genre) {
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})

	total := int64(len(out))
	start := min(offset, len(out))
	end := min(offset+limit, len(out))

	return out[start:end], total, nil
}

func (m *Memory) UpdateStock(ctx context.Context, id int, stock int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.books[id]
	if !ok {
		return ErrNotFound
	}
	if stock < 1 {
		return ErrInvalid
	}

	b.Stock = stock
	return nil

}
func (m *Memory) Create(ctx context.Context, b Book) (Book, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	b.ID = m.nextBookID
	m.nextBookID++
	m.books[b.ID] = b
	return b, nil
}

func (m *Memory) Update(ctx context.Context, id int, b Book) (Book, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.books[id]; !ok {
		return Book{}, ErrNotFound
	}
	b.ID = id
	m.books[id] = b

	return b, nil

}
func (m *Memory) Delete(ctx context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.books[id]; !ok {
		return ErrNotFound
	}

	delete(m.books, id)
	return nil
}
func (m *Memory) Place(ctx context.Context, customerID int, items []ItemInput) (int, error) {
	if len(items) == 0 {
		return 0, fmt.Errorf("items must not be empty: %w", ErrInvalid)
	}
	qty := make(map[int]int)
	for _, it := range items {
		if it.Qty < 1 {
			return 0, fmt.Errorf("qty must be >= 1: %w", ErrInvalid)
		}
		qty[it.BookID] += it.Qty
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.customers[customerID] {
		return 0, fmt.Errorf("customer %d: %w", customerID, ErrNotFound)
	}

	for id, q := range qty {
		b, ok := m.books[id]
		if !ok {
			return 0, fmt.Errorf("book %d: %w", id, ErrNotFound)
		}
		if b.Stock < q {
			return 0, fmt.Errorf("book %d: only %d in stock, want %d: %w",
				id, b.Stock, q, ErrUnavailable)
		}
	}

	merged := make([]ItemInput, 0, len(qty))
	for id, q := range qty {
		b := m.books[id]
		b.Stock -= q
		m.books[id] = b
		merged = append(merged, ItemInput{BookID: id, Qty: q})
	}

	orderID := m.nextOrdID
	m.nextOrdID++
	m.orders[orderID] = order{ID: orderID, CustomerID: customerID, Items: merged}
	return orderID, nil
}
