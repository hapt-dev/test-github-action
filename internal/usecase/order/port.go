package order

import (
	"context"

	domaininventory "github.com/phamtuanha21092003/golang-to-ser/internal/domain/inventory"
	domainorder "github.com/phamtuanha21092003/golang-to-ser/internal/domain/order"
	domainproduct "github.com/phamtuanha21092003/golang-to-ser/internal/domain/product"
)

type CreateOrderItemInput struct {
	ProductID int64
	Quantity  int
}

type CreateOrderInput struct {
	UserID int64
	Items  []CreateOrderItemInput
}

type ProductRepository interface {
	GetByID(ctx context.Context, id int64) (*domainproduct.Product, error)
}

type InventoryRepository interface {
	GetByProductID(ctx context.Context, productID int64) (*domaininventory.Inventory, error)
	UpdateAvailableQuantity(ctx context.Context, productID int64, quantity int) error
}

type OrderRepository interface {
	Create(ctx context.Context, o *domainorder.Order) (int64, error)
}

type UseCase interface {
	CreateOrder(ctx context.Context, in CreateOrderInput) (*domainorder.Order, error)
}
