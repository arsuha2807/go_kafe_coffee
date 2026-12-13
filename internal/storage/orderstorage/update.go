package orderstorage

import (
	"context"

	"coffee/internal/models"
)

func (storage Storage) SetStatus(ctx context.Context, id int64, previous, next string) (models.Order, error) {
	result, err := storage.Pool.Exec(ctx, `UPDATE orders SET status = $1 WHERE id = $2 AND status = $3`, next, id, previous)
	if err != nil {
		return models.Order{}, err
	}
	if result.RowsAffected() == 0 {
		return models.Order{}, models.ErrConflict
	}
	return storage.GetOrder(ctx, id)
}
