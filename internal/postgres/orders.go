package postgres

import (
	"context"
	"database/sql"
	"errors"
	"sort"

	"github.com/nikich404/pre-trainee-practice/internal/store"
)

type OrderRepo struct {
	db *sql.DB
}

func NewOrderRepo(db *sql.DB) *OrderRepo {
	return &OrderRepo{db: db}
}

func (r *OrderRepo) Place(ctx context.Context, customerID int, items []store.ItemInput) (int, error) {
	if len(items) == 0 {
		return 0, store.ErrInvalid
	}
	qty := make(map[int]int)
	for _, it := range items {
		if it.Qty < 1 {
			return 0, store.ErrInvalid
		}
		qty[it.BookID] += it.Qty
	}

	ids := make([]int, 0, len(qty))
	for id := range qty {
		ids = append(ids, id)
	}
	sort.Ints(ids)


	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var found int
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM customers WHERE id = $1`, customerID).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, store.ErrNotFound
	}
	if err != nil {
		return 0, err
	}

	prices := make(map[int]int)
	for _, id := range ids {
		var stock, price int
		err := tx.QueryRowContext(ctx,
			`SELECT stock, price_cents FROM books WHERE id = $1 FOR UPDATE`, id,
		).Scan(&stock, &price)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, store.ErrNotFound
		}
		if err != nil {
			return 0, err
		}
		if stock < qty[id] {
			return 0, store.ErrUnavailable
		}
		prices[id] = price
	}

	var orderID int
	err = tx.QueryRowContext(ctx,
		`INSERT INTO orders (customer_id, created_at) VALUES ($1, now()) RETURNING id`,
		customerID).Scan(&orderID)
	if err != nil {
		return 0, err
	}

	for _, id := range ids {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO order_items (order_id, book_id, qty, unit_price_cents)
             VALUES ($1, $2, $3, $4)`, orderID, id, qty[id], prices[id])
		if err != nil {
			return 0, err
		}
		_, err = tx.ExecContext(ctx,
			`UPDATE books SET stock = stock - $1 WHERE id = $2`, qty[id], id)
		if err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return orderID, nil
}