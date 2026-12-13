package orderstorage

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	Pool *pgxpool.Pool
}

func New(databaseURL string) (*Storage, error) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	storage := &Storage{Pool: pool}
	err = storage.initTables(ctx)
	if err != nil {
		pool.Close()
		return nil, err
	}
	return storage, nil
}

func (storage Storage) initTables(ctx context.Context) error {
	orders := `
		CREATE TABLE IF NOT EXISTS orders (
			id BIGSERIAL PRIMARY KEY,
			status TEXT NOT NULL CHECK (status IN ('created', 'preparing', 'ready')),
			total_kopecks BIGINT NOT NULL CHECK (total_kopecks > 0),
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`

	orderItems := `
		CREATE TABLE IF NOT EXISTS order_items (
			order_id BIGINT NOT NULL REFERENCES orders(id),
			menu_item_id BIGINT NOT NULL,
			name VARCHAR(120) NOT NULL,
			price_kopecks BIGINT NOT NULL CHECK (price_kopecks > 0),
			quantity BIGINT NOT NULL CHECK (quantity BETWEEN 1 AND 1000),
			PRIMARY KEY (order_id, menu_item_id)
		)`

	tables := []string{orders, orderItems}
	for index := range tables {
		result, err := storage.Pool.Exec(ctx, tables[index])
		if err != nil {
			return err
		}
		log.Print(result.String())
	}
	return nil
}
