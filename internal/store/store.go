package store

import (
	"context"
	"errors"
)

var (
	ErrNotFound    = errors.New("not found")
	ErrInvalid     = errors.New("invalid")
	ErrUnavailable = errors.New("unavailable") // not enough stock
	ErrConflict    = errors.New("conflict")
)

type Book struct {
	ID         int    `json:"id"`
	AuthorID   int    `json:"author_id"`
	Title      string `json:"title"`
	Year       int    `json:"year"`
	Genre      string `json:"genre"`
	PriceCents int    `json:"price_cents"`
	Stock      int    `json:"stock"`
}

type ItemInput struct {
	BookID int `json:"book_id"`
	Qty    int `json:"qty"`
}

type BookRepository interface {
	Get(ctx context.Context, id int) (Book, error)
	List(ctx context.Context, genre string, limit, offset int) ([]Book, int64, error)
	Create(ctx context.Context, b Book) (Book, error)
	Update(ctx context.Context, id int, b Book) (Book, error)
	Delete(ctx context.Context, id int) error
}

type OrderRepository interface {
	Place(ctx context.Context, customerID int, items []ItemInput) (orderID int, err error)
}
