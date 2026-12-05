package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/nikich404/pre-trainee-practice/internal/store"
)

type BookRepo struct {
	db *sql.DB
}

func (r *BookRepo) Get(ctx context.Context, id int) (store.Book, error) {
	var b store.Book
	err := r.db.QueryRowContext(ctx,
		`SELECT id, author_id, title, year, genre, price_cents, stock
         FROM books WHERE id = $1`, id).Scan(&b.ID, &b.AuthorID, &b.Title, &b.Year, &b.Genre, &b.PriceCents, &b.Stock)
	if errors.Is(err, sql.ErrNoRows) {
		return store.Book{}, store.ErrNotFound
	}
	if err != nil {
		return store.Book{}, err
	}
	return b, nil
}

func (r *BookRepo) List(ctx context.Context, genre string) ([]store.Book, error) {

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, author_id, title, year, genre, price_cents, stock
         FROM books
         WHERE $1 = '' OR genre = $1
         ORDER BY id`, genre)
	if err != nil {
		return nil, err
	}
	rows.Close()

	var books []store.Book
	for rows.Next() {
		var b store.Book
		if err := rows.Scan(&b.ID, &b.AuthorID, &b.Title, &b.Year, &b.Genre, &b.PriceCents, &b.Stock); err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return books, nil
}
