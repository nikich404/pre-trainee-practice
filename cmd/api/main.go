package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/nikich404/pre-trainee-practice/internal/httpapi"
	"github.com/nikich404/pre-trainee-practice/internal/postgres"
	"github.com/nikich404/pre-trainee-practice/internal/store"
)

func main() {
	var h httpapi.Handler

	if url := os.Getenv("DATABASE_URL"); url == "" {
		mem := store.NewMemory()
		h = httpapi.Handler{Books: mem, Orders: mem}
		log.Println("using in-memory store")
	} else {
		db, err := sql.Open("pgx", url)
		if err != nil {
			log.Fatal("open db: ", err)
		}
		defer db.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = db.PingContext(ctx)
		cancel()
		if err != nil {
			log.Fatal("ping db: ", err)
		}

		h = httpapi.Handler{
			Books:  postgres.NewBookRepo(db),
			Orders: postgres.NewOrderRepo(db),
			Ready:  db.PingContext,
		}
		log.Println("using postgres")
	}

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           h.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("listening on", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
