package order

import "errors"

var (
	ErrEmptyItems      = errors.New("order must have at least one item")
	ErrInvalidQuantity = errors.New("quantity must be greater than zero")
)

type Status string

const StatusPending Status = "PENDING"

type Item struct {
	ProductID   int64
	ProductName string
	Price       float64
	Quantity    int
}

type Order struct {
	ID          int64
	UserID      int64
	Status      Status
	TotalAmount float64
	Items       []Item
}
