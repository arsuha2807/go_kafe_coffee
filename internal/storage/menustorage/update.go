package menustorage

import (
	"context"
	"errors"

	"coffee/internal/models"

	"github.com/jackc/pgx/v5"
)

func (storage Storage) UpdateMenuItem(ctx context.Context, id int64, input models.MenuInput) (models.MenuItem, error) {
	query := `
		UPDATE menu_items
		SET name = $1, price_kopecks = $2, available = $3
		WHERE id = $4
		RETURNING id, name, price_kopecks, available`
	row := storage.Pool.QueryRow(ctx, query, input.Name, input.PriceKopecks, input.Available, id)
	var item models.MenuItem
	err := row.Scan(&item.ID, &item.Name, &item.PriceKopecks, &item.Available)
	if errors.Is(err, pgx.ErrNoRows) {
		return item, models.ErrNotFound
	}
	return item, err
}
