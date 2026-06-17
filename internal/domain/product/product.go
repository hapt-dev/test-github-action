package product

import "errors"

var ErrNotFound = errors.New("product not found")

type Product struct {
	ID          int64
	Name        string
	SKU         string
	Description string
	Price       float64
	Status      string
}
