package menustorage

import (
	"context"

	"coffee/internal/models"
)

func (storage Storage) CreateMenuItem(ctx context.Context, input models.MenuInput) (models.MenuItem, error) {
	query := `
		INSERT INTO menu_items (name, price_kopecks, available)
		VALUES ($1, $2, $3)
		RETURNING id, name, price_kopecks, available`
	row := storage.Pool.QueryRow(ctx, query, input.Name, input.PriceKopecks, input.Available)
	var item models.MenuItem
	err := row.Scan(&item.ID, &item.Name, &item.PriceKopecks, &item.Available)
	return item, err
}
