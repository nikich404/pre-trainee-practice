package httpapi

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/nikich404/pre-trainee-practice/internal/store"
)

type bookInput struct {
	AuthorID   int    `json:"author_id"`
	Title      string `json:"title"`
	Year       int    `json:"year"`
	Genre      string `json:"genre"`
	PriceCents int    `json:"price_cents"`
	Stock      int    `json:"stock"`
}

func parseID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return 0, fmt.Errorf("id must be an integer")
	}
	return id, nil
}

func (in bookInput) toBook() (store.Book, error) {
	title := strings.TrimSpace(in.Title)
	switch {
	case title == "":
		return store.Book{}, errors.New("title must not be empty")
	case in.Year < 1000 || in.Year > 2100:
		return store.Book{}, errors.New("year must be in 1000..2100")
	case in.PriceCents < 0:
		return store.Book{}, errors.New("price_cents must be >= 0")
	case in.Stock < 0:
		return store.Book{}, errors.New("stock must be >= 0")
	case in.AuthorID <= 0:
		return store.Book{}, errors.New("author_id must be > 0")
	}
	return store.Book{
		AuthorID:   in.AuthorID,
		Title:      title,
		Year:       in.Year,
		Genre:      in.Genre,
		PriceCents: in.PriceCents,
		Stock:      in.Stock,
	}, nil
}

func (h Handler) GetBook(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}

	book, err := h.Books.Get(r.Context(), id)
	if err != nil {

		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, book)
}
func intParam(r *http.Request, name string, def, min, max int) (int, error) {
	s := r.URL.Query().Get(name)
	if s == "" {
		return def, nil
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	if v < min || v > max {
		return 0, fmt.Errorf("%s must be in %d..%d", name, min, max)
	}
	return v, nil
}
func (h Handler) ListBooks(w http.ResponseWriter, r *http.Request) {
	limit, err := intParam(r, "limit", 20, 0, 100)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	offset, err := intParam(r, "offset", 0, 0, math.MaxInt32)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}

	items, total, err := h.Books.List(r.Context(), r.URL.Query().Get("genre"), limit, offset)
	if err != nil {
		handleStoreError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":  items,
		"limit":  limit,
		"offset": offset,
		"total":  total,
	})
}

func (h Handler) CreateBook(w http.ResponseWriter, r *http.Request) {
	var in bookInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	book, err := in.toBook()
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	created, err := h.Books.Create(r.Context(), book)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/books/%d", created.ID))
	writeJSON(w, http.StatusCreated, created)
}
func (h Handler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	var in bookInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	book, err := in.toBook()
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	updated, err := h.Books.Update(r.Context(), id, book)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}
func (h Handler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	if err := h.Books.Delete(r.Context(), id); err != nil {
		handleStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
