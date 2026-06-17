package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	domaininventory "github.com/phamtuanha21092003/golang-to-ser/internal/domain/inventory"
	"github.com/phamtuanha21092003/golang-to-ser/internal/usecase/order"
	"github.com/phamtuanha21092003/golang-to-ser/platform/database"
)

type inventoryRepository struct {
	db *database.SqlxDatabase
}

func NewInventoryRepository(db *database.SqlxDatabase) order.InventoryRepository {
	return &inventoryRepository{db: db}
}

type inventoryRow struct {
	ID                int64 `db:"id"`
	ProductID         int64 `db:"product_id"`
	AvailableQuantity int   `db:"available_quantity"`
	ReservedQuantity  int   `db:"reserved_quantity"`
}

func (r *inventoryRepository) GetByProductID(ctx context.Context, productID int64) (*domaininventory.Inventory, error) {
	const query = `
		SELECT id, product_id, available_quantity, reserved_quantity
		FROM inventories
		WHERE product_id = $1
	`

	var row inventoryRow
	if err := r.db.GetContext(ctx, &row, query, productID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domaininventory.ErrNotFound
		}
		return nil, fmt.Errorf("get inventory: %w", err)
	}

	return &domaininventory.Inventory{
		ID:                row.ID,
		ProductID:         row.ProductID,
		AvailableQuantity: row.AvailableQuantity,
		ReservedQuantity:  row.ReservedQuantity,
	}, nil
}

func (r *inventoryRepository) UpdateAvailableQuantity(ctx context.Context, productID int64, quantity int) error {
	const query = `
		UPDATE inventories
		SET available_quantity = $1, updated_at = NOW()
		WHERE product_id = $2
	`

	result, err := r.db.ExecContext(ctx, query, quantity, productID)
	if err != nil {
		return fmt.Errorf("update inventory: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update inventory rows affected: %w", err)
	}
	if rows == 0 {
		return domaininventory.ErrNotFound
	}

	return nil
}
