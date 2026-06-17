package main

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	totalProducts = 1_000_000

	ordersPerProduct = 100

	chunkSize = 1000

	workers = 8
)

var productIDs = make([]uuid.UUID, totalProducts)

func main() {

	ctx, cancel :=
		context.WithTimeout(
			context.Background(),
			3*time.Hour,
		)

	defer cancel()

	cfg, err :=
		pgxpool.ParseConfig(
			"postgres://postgres:123456@localhost:5432/home?sslmode=disable",
		)

	if err != nil {
		panic(err)
	}

	cfg.MaxConns = 16

	db, err :=
		pgxpool.NewWithConfig(
			ctx,
			cfg,
		)

	if err != nil {
		panic(err)
	}

	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		panic(err)
	}

	fmt.Println("postgres connected")

	seedProducts(ctx, db)

	seedInventories(ctx, db)

	seedOrders(ctx, db)

	fmt.Println("DONE")
}

func newUUID() uuid.UUID {

	id, err :=
		uuid.NewV7()

	if err != nil {
		panic(err)
	}

	return id
}

func seedProducts(
	ctx context.Context,
	db *pgxpool.Pool,
) {

	fmt.Println("products")

	jobs := make(chan int)

	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {

		wg.Add(1)

		go func(seed int) {

			defer wg.Done()

			r := rand.New(
				rand.NewSource(
					int64(seed) + time.Now().UnixNano(),
				),
			)

			for start := range jobs {

				query := `
				INSERT INTO products
				(
					id,
					name,
					sku,
					description,
					price,
					status
				)
				VALUES
				`

				args := []any{}

				values := []string{}

				for i := start; i < start+chunkSize &&
					i <= totalProducts; i++ {

					id := newUUID()

					productIDs[i-1] = id

					pos := len(args) + 1

					values = append(
						values,
						fmt.Sprintf(
							"($%d,$%d,$%d,$%d,$%d,$%d)",
							pos,
							pos+1,
							pos+2,
							pos+3,
							pos+4,
							pos+5,
						),
					)

					args = append(
						args,

						id,

						fmt.Sprintf(
							"Product %d",
							i,
						),

						uuid.NewString(),

						"demo product",

						r.Float64()*1000,

						"ACTIVE",
					)

				}

				_, err :=
					db.Exec(
						ctx,
						query+strings.Join(values, ","),
						args...,
					)

				if err != nil {
					panic(err)
				}

			}

		}(w)

	}

	for i := 1; i <= totalProducts; i += chunkSize {

		jobs <- i
	}

	close(jobs)

	wg.Wait()

	fmt.Println("products done")
}

func seedInventories(
	ctx context.Context,
	db *pgxpool.Pool,
) {

	fmt.Println("inventories")

	jobs := make(chan int)

	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {

		wg.Add(1)

		go func(seed int) {

			defer wg.Done()

			r := rand.New(
				rand.NewSource(
					int64(seed) + time.Now().UnixNano(),
				),
			)

			for start := range jobs {

				query := `
				INSERT INTO inventories
				(
					id,
					product_id,
					available_quantity,
					reserved_quantity
				)
				VALUES
				`

				args := []any{}

				values := []string{}

				for i := start; i < start+chunkSize &&
					i <= totalProducts; i++ {

					pos := len(args) + 1

					values = append(
						values,
						fmt.Sprintf(
							"($%d,$%d,$%d,$%d)",
							pos,
							pos+1,
							pos+2,
							pos+3,
						),
					)

					args = append(
						args,

						newUUID(),

						productIDs[i-1],

						r.Intn(1000),

						0,
					)

				}

				_, err :=
					db.Exec(
						ctx,
						query+strings.Join(values, ","),
						args...,
					)

				if err != nil {
					panic(err)
				}

			}

		}(w)

	}

	for i := 1; i <= totalProducts; i += chunkSize {

		jobs <- i
	}

	close(jobs)

	wg.Wait()

	fmt.Println("inventories done")
}

func seedOrders(
	ctx context.Context,
	db *pgxpool.Pool,
) {

	fmt.Println("orders")

	jobs := make(chan int)

	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {

		wg.Add(1)

		go func(seed int) {

			defer wg.Done()

			r := rand.New(
				rand.NewSource(
					int64(seed) + time.Now().UnixNano(),
				),
			)

			for productIndex := range jobs {

				orderQuery := `
				INSERT INTO orders
				(
					id,
					user_id,
					status,
					total_amount
				)
				VALUES
				`

				itemQuery := `
				INSERT INTO order_items
				(
					id,
					order_id,
					product_id,
					product_name,
					price,
					quantity
				)
				VALUES
				`

				orderArgs := []any{}

				itemArgs := []any{}

				orderValues := []string{}

				itemValues := []string{}

				productID :=
					productIDs[productIndex-1]

				for i := 0; i < ordersPerProduct; i++ {

					orderID :=
						newUUID()

					pos :=
						len(orderArgs) + 1

					orderValues = append(
						orderValues,
						fmt.Sprintf(
							"($%d,$%d,$%d,$%d)",
							pos,
							pos+1,
							pos+2,
							pos+3,
						),
					)

					orderArgs = append(
						orderArgs,

						orderID,

						newUUID(),

						randomStatus(),

						r.Float64()*5000,
					)

					for j := 0; j < r.Intn(5)+1; j++ {

						pos =
							len(itemArgs) + 1

						itemValues = append(
							itemValues,
							fmt.Sprintf(
								"($%d,$%d,$%d,$%d,$%d,$%d)",
								pos,
								pos+1,
								pos+2,
								pos+3,
								pos+4,
								pos+5,
							),
						)

						itemArgs = append(
							itemArgs,

							newUUID(),

							orderID,

							productID,

							"product",

							r.Float64()*1000,

							r.Intn(10)+1,
						)

					}

				}

				_, err :=
					db.Exec(
						ctx,
						orderQuery+strings.Join(orderValues, ","),
						orderArgs...,
					)

				if err != nil {
					panic(err)
				}

				_, err =
					db.Exec(
						ctx,
						itemQuery+strings.Join(itemValues, ","),
						itemArgs...,
					)

				if err != nil {
					panic(err)
				}

			}

		}(w)

	}

	for i := 1; i <= totalProducts; i++ {

		jobs <- i

	}

	close(jobs)

	wg.Wait()

	fmt.Println("orders done")
}

func randomStatus() string {

	switch rand.Intn(5) {

	case 0:
		return "PENDING"

	case 1:
		return "PAID"

	case 2:
		return "SHIPPED"

	case 3:
		return "COMPLETED"

	default:
		return "CANCELLED"
	}
}
