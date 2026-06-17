package postgres

import (
	"context"
	"fmt"

	domainorder "github.com/phamtuanha21092003/golang-to-ser/internal/domain/order"
	"github.com/phamtuanha21092003/golang-to-ser/internal/usecase/order"
	"github.com/phamtuanha21092003/golang-to-ser/platform/database"
)

type orderRepository struct {
	db *database.SqlxDatabase
}

func NewOrderRepository(db *database.SqlxDatabase) order.OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(ctx context.Context, o *domainorder.Order) (int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer r.db.RollBack(tx)

	const insertOrder = `
		INSERT INTO orders (user_id, status, total_amount)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	var orderID int64
	if err := tx.GetContext(ctx, &orderID, insertOrder, o.UserID, string(o.Status), o.TotalAmount); err != nil {
		return 0, fmt.Errorf("insert order: %w", err)
	}

	const insertItem = `
		INSERT INTO order_items (order_id, product_id, product_name, price, quantity)
		VALUES ($1, $2, $3, $4, $5)
	`

	for _, item := range o.Items {
		if _, err := tx.ExecContext(
			ctx,
			insertItem,
			orderID,
			item.ProductID,
			item.ProductName,
			item.Price,
			item.Quantity,
		); err != nil {
			return 0, fmt.Errorf("insert order item: %w", err)
		}
	}

	if err := r.db.Commit(tx); err != nil {
		return 0, fmt.Errorf("commit order: %w", err)
	}

	return orderID, nil
}
