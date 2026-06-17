package rest

import (
	"encoding/json"
	"errors"
	"net/http"

	domaininventory "github.com/phamtuanha21092003/golang-to-ser/internal/domain/inventory"
	domainorder "github.com/phamtuanha21092003/golang-to-ser/internal/domain/order"
	domainproduct "github.com/phamtuanha21092003/golang-to-ser/internal/domain/product"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := err.Error()

	switch {
	case errors.Is(err, domainorder.ErrEmptyItems),
		errors.Is(err, domainorder.ErrInvalidQuantity):
		status = http.StatusBadRequest
	case errors.Is(err, domainproduct.ErrNotFound),
		errors.Is(err, domaininventory.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domaininventory.ErrInsufficientStock):
		status = http.StatusConflict
	}

	writeJSON(w, status, errorResponse{Error: message})
}
