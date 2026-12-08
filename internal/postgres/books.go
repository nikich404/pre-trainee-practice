package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/nikich404/pre-trainee-practice/internal/store"
)

type BookRepo struct {
	db *sql.DB
}

func NewBookRepo(db *sql.DB) *BookRepo {
	return &BookRepo{db: db}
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

func (r *BookRepo) List(ctx context.Context, genre string, limit, offset int) ([]store.Book, int64, error) {
	var total int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM books WHERE $1::text = '' OR genre = $1`, genre,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, author_id, title, year, genre, price_cents, stock
         FROM books
         WHERE $1::text = '' OR genre = $1
         ORDER BY id
         LIMIT $2 OFFSET $3`, genre, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	books := make([]store.Book, 0)
	for rows.Next() {
		var b store.Book
		if err := rows.Scan(&b.ID, &b.AuthorID, &b.Title, &b.Year, &b.Genre, &b.PriceCents, &b.Stock); err != nil {
			return nil, 0, err
		}
		books = append(books, b)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return books, total, nil
}
func (r *BookRepo) authorExists(ctx context.Context, id int) (bool, error) {
	var ok bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM authors WHERE id = $1)`, id).Scan(&ok)
	return ok, err
}
func (r *BookRepo) Create(ctx context.Context, b store.Book) (store.Book, error) {
	ok, err := r.authorExists(ctx, b.AuthorID)
	if err != nil {
		return store.Book{}, err
	}
	if !ok {
		return store.Book{}, fmt.Errorf("author %d does not exist: %w", b.AuthorID, store.ErrInvalid)
	}

	err = r.db.QueryRowContext(ctx,
		`INSERT INTO books (author_id, title, year, genre, price_cents, stock)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id`,
		b.AuthorID, b.Title, b.Year, b.Genre, b.PriceCents, b.Stock,
	).Scan(&b.ID)
	if err != nil {
		return store.Book{}, err
	}
	return b, nil
}
func (r *BookRepo) Update(ctx context.Context, id int, b store.Book) (store.Book, error) {
	ok, err := r.authorExists(ctx, b.AuthorID)
	if err != nil {
		return store.Book{}, err
	}
	if !ok {
		return store.Book{}, fmt.Errorf("author %d does not exist: %w", b.AuthorID, store.ErrInvalid)
	}

	err = r.db.QueryRowContext(ctx,
		`UPDATE books
		 SET author_id = $2, title = $3, year = $4, genre = $5, price_cents = $6, stock = $7
		 WHERE id = $1
		 RETURNING id`,
		id, b.AuthorID, b.Title, b.Year, b.Genre, b.PriceCents, b.Stock,
	).Scan(&b.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return store.Book{}, fmt.Errorf("book %d: %w", id, store.ErrNotFound)
	}
	if err != nil {
		return store.Book{}, err
	}
	return b, nil
}
func (r *BookRepo) Delete(ctx context.Context, id int) error {
	var referenced bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM order_items WHERE book_id = $1)`, id,
	).Scan(&referenced)
	if err != nil {
		return err
	}
	if referenced {
		return fmt.Errorf("book %d is referenced by orders: %w", id, store.ErrConflict)
	}

	res, err := r.db.ExecContext(ctx, `DELETE FROM books WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("book %d: %w", id, store.ErrNotFound)
	}
	return nil
}
