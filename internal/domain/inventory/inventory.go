package inventory

import "errors"

var ErrInsufficientStock = errors.New("insufficient stock")
var ErrNotFound = errors.New("inventory not found")

type Inventory struct {
	ID                int64
	ProductID         int64
	AvailableQuantity int
	ReservedQuantity  int
}
