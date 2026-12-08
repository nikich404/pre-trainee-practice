package httpapi

import (
	"context"
	"net/http"

	"github.com/nikich404/pre-trainee-practice/internal/store"
)

type Handler struct {
	Books  store.BookRepository
	Orders store.OrderRepository
	Ready  func(context.Context) error
}

func (h Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/books", h.ListBooks)
	mux.HandleFunc("POST /api/books", h.CreateBook)
	mux.HandleFunc("GET /api/books/{id}", h.GetBook)
	mux.HandleFunc("PUT /api/books/{id}", h.UpdateBook)
	mux.HandleFunc("DELETE /api/books/{id}", h.DeleteBook)

	mux.HandleFunc("POST /api/orders", h.PlaceOrder)

	return mux
}
