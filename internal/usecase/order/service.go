package order

import (
	"context"
	"fmt"

	domaininventory "github.com/phamtuanha21092003/golang-to-ser/internal/domain/inventory"
	domainorder "github.com/phamtuanha21092003/golang-to-ser/internal/domain/order"
)

type service struct {
	orders      OrderRepository
	products    ProductRepository
	inventories InventoryRepository
}

func New(
	orders OrderRepository,
	products ProductRepository,
	inventories InventoryRepository,
) UseCase {
	return &service{
		orders:      orders,
		products:    products,
		inventories: inventories,
	}
}

func (s *service) CreateOrder(ctx context.Context, in CreateOrderInput) (*domainorder.Order, error) {
	if len(in.Items) == 0 {
		return nil, domainorder.ErrEmptyItems
	}

	o := &domainorder.Order{
		UserID: in.UserID,
		Status: domainorder.StatusPending,
		Items:  make([]domainorder.Item, 0, len(in.Items)),
	}

	for _, item := range in.Items {
		if item.Quantity <= 0 {
			return nil, domainorder.ErrInvalidQuantity
		}

		p, err := s.products.GetByID(ctx, item.ProductID)
		if err != nil {
			return nil, err
		}

		inv, err := s.inventories.GetByProductID(ctx, item.ProductID)
		if err != nil {
			return nil, err
		}

		if inv.AvailableQuantity < item.Quantity {
			return nil, fmt.Errorf("%w for product %d", domaininventory.ErrInsufficientStock, item.ProductID)
		}

		// Naive read-modify-write: intentionally not atomic for concurrency testing.
		newQty := inv.AvailableQuantity - item.Quantity
		if err := s.inventories.UpdateAvailableQuantity(ctx, item.ProductID, newQty); err != nil {
			return nil, err
		}

		lineTotal := p.Price * float64(item.Quantity)
		o.TotalAmount += lineTotal
		o.Items = append(o.Items, domainorder.Item{
			ProductID:   p.ID,
			ProductName: p.Name,
			Price:       p.Price,
			Quantity:    item.Quantity,
		})
	}

	id, err := s.orders.Create(ctx, o)
	if err != nil {
		return nil, err
	}

	o.ID = id
	return o, nil
}
