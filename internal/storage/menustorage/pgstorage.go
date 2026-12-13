package menustorage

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
	menuItems := `
		CREATE TABLE IF NOT EXISTS menu_items (
			id BIGSERIAL PRIMARY KEY,
			name VARCHAR(120) NOT NULL,
			price_kopecks BIGINT NOT NULL CHECK (price_kopecks > 0),
			available BOOLEAN NOT NULL DEFAULT true,
			ordered_quantity BIGINT NOT NULL DEFAULT 0
		)`

	processedEvents := `
		CREATE TABLE IF NOT EXISTS processed_events (event_id VARCHAR(128) PRIMARY KEY)`

	tables := []string{menuItems, processedEvents}
	for index := range tables {
		result, err := storage.Pool.Exec(ctx, tables[index])
		if err != nil {
			return err
		}
		log.Print(result.String())
	}
	err := storage.migrateStats(ctx)
	if err != nil {
		return err
	}
	return storage.addStarterMenu(ctx)
}

func (storage Storage) addStarterMenu(ctx context.Context) error {
	var count int
	err := storage.Pool.QueryRow(ctx, "SELECT count(*) FROM menu_items").Scan(&count)
	if err != nil || count > 0 {
		return err
	}
	result, err := storage.Pool.Exec(ctx, `
		INSERT INTO menu_items (name, price_kopecks)
		VALUES ('Капучино', 22000), ('Американо', 15000), ('Печенье', 18000)
	`)
	if err != nil {
		return err
	}
	log.Print("Menu items added: ", result.RowsAffected())
	return nil
}

func (storage Storage) migrateStats(ctx context.Context) error {
	var columns int
	err := storage.Pool.QueryRow(ctx, `
		SELECT count(*) FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'menu_items'
		AND column_name = 'ordered_quantity'`).Scan(&columns)
	if err != nil || columns > 0 {
		return err
	}

	result, err := storage.Pool.Exec(ctx, `
		ALTER TABLE menu_items ADD COLUMN ordered_quantity BIGINT NOT NULL DEFAULT 0;
		UPDATE menu_items SET ordered_quantity = item_stats.ordered_quantity
		FROM item_stats WHERE menu_items.id = item_stats.item_id`)
	if err != nil {
		return err
	}
	log.Print("Migrated menu statistics: ", result.RowsAffected())
	return nil
}
