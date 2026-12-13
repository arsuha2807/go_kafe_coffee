package orderstorage

import (
	"context"

	"coffee/internal/models"
)

func (storage Storage) SaveOrder(ctx context.Context, order models.Order) (models.Order, error) {
	tx, err := storage.Pool.Begin(ctx)
	if err != nil {
		return models.Order{}, err
	}
	defer tx.Rollback(context.Background())

	const addOrder = `
		INSERT INTO orders (status, total_kopecks)
		VALUES ($1, $2)
		RETURNING id, created_at`
	err = tx.QueryRow(ctx, addOrder, order.Status, order.TotalKopecks).Scan(&order.ID, &order.CreatedAt)
	if err != nil {
		return models.Order{}, err
	}

	const addItem = `
		INSERT INTO order_items (order_id, menu_item_id, name, price_kopecks, quantity)
		VALUES ($1, $2, $3, $4, $5)`
	for index := range order.Items {
		item := order.Items[index]
		result, err := tx.Exec(ctx, addItem, order.ID, item.ItemID,
			item.Name, item.PriceKopecks, item.Quantity)
		if err != nil {
			return models.Order{}, err
		}
		if result.RowsAffected() == 0 {
			return models.Order{}, models.ErrConflict
		}
	}

	return order, tx.Commit(ctx)
}
