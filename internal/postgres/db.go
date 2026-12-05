package postgres

import (
	"context"
	"database/sql"
	"time"
)

func Open(dsc string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsc)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
func NewBookRepo(db *sql.DB) *BookRepo {
	return &BookRepo{db: db}
}
