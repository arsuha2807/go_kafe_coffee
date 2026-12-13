package menustorage

import (
	"context"

	"coffee/internal/models"

	"github.com/jackc/pgx/v5"
)

func (storage Storage) ListMenu(ctx context.Context) ([]models.MenuItem, error) {
	rows, err := storage.Pool.Query(ctx, `
		SELECT id, name, price_kopecks, available
		FROM menu_items
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	return readMenu(rows)
}

func (storage Storage) GetMenuItems(ctx context.Context, ids []int64) ([]models.MenuItem, error) {
	rows, err := storage.Pool.Query(ctx, `
		SELECT id, name, price_kopecks, available
		FROM menu_items
		WHERE id = ANY($1)
		ORDER BY id
	`, ids)
	if err != nil {
		return nil, err
	}
	return readMenu(rows)
}

func readMenu(rows pgx.Rows) ([]models.MenuItem, error) {
	defer rows.Close()
	items := []models.MenuItem{}
	for rows.Next() {
		var item models.MenuItem
		err := rows.Scan(&item.ID, &item.Name, &item.PriceKopecks, &item.Available)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
