package httpapi

import (
	"errors"
	"net/http"

	"github.com/nikich404/pre-trainee-practice/internal/store"
)

type orderInput struct {
	CustomerID int               `json:"customer_id"`
	Items      []store.ItemInput `json:"items"`
}

func (h Handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	var in orderInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}

	if err := in.validate(); err != nil {
		writeError(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}

	orderID, err := h.Orders.Place(r.Context(), in.CustomerID, in.Items)
	if err != nil {
		handleStoreError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]int{
		"id":          orderID,
		"customer_id": in.CustomerID,
	})
}

func (in orderInput) validate() error {
	if in.CustomerID <= 0 {
		return errors.New("customer_id must be > 0")
	}
	if len(in.Items) == 0 {
		return errors.New("items must not be empty")
	}
	for _, it := range in.Items {
		if it.BookID <= 0 {
			return errors.New("book_id must be > 0")
		}
		if it.Qty < 1 {
			return errors.New("qty must be >= 1")
		}
	}
	return nil
}
