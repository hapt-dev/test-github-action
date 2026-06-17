package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	domainproduct "github.com/phamtuanha21092003/golang-to-ser/internal/domain/product"
	"github.com/phamtuanha21092003/golang-to-ser/internal/usecase/order"
	"github.com/phamtuanha21092003/golang-to-ser/platform/database"
)

type productRepository struct {
	db *database.SqlxDatabase
}

func NewProductRepository(db *database.SqlxDatabase) order.ProductRepository {
	return &productRepository{db: db}
}

type productRow struct {
	ID          int64          `db:"id"`
	Name        string         `db:"name"`
	SKU         string         `db:"sku"`
	Description sql.NullString `db:"description"`
	Price       float64        `db:"price"`
	Status      string         `db:"status"`
}

func (r *productRepository) GetByID(ctx context.Context, id int64) (*domainproduct.Product, error) {
	const query = `
		SELECT id, name, sku, description, price::double precision AS price, status
		FROM products
		WHERE id = $1
	`

	var row productRow
	if err := r.db.GetContext(ctx, &row, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domainproduct.ErrNotFound
		}
		return nil, fmt.Errorf("get product: %w", err)
	}

	return rowToProduct(row), nil
}

func rowToProduct(row productRow) *domainproduct.Product {
	p := &domainproduct.Product{
		ID:     row.ID,
		Name:   row.Name,
		SKU:    row.SKU,
		Price:  row.Price,
		Status: row.Status,
	}
	if row.Description.Valid {
		p.Description = row.Description.String
	}
	return p
}
