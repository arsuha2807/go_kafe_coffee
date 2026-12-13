package orderstorage

import (
	"context"
	"errors"

	"coffee/internal/models"

	"github.com/jackc/pgx/v5"
)

func (storage Storage) GetOrder(ctx context.Context, id int64) (models.Order, error) {
	var order models.Order
	err := storage.Pool.QueryRow(ctx, `
		SELECT id, status, total_kopecks, created_at
		FROM orders
		WHERE id = $1
	`, id).Scan(&order.ID, &order.Status, &order.TotalKopecks, &order.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return order, models.ErrNotFound
	}
	if err != nil {
		return order, err
	}

	order.Items, err = storage.GetOrderItems(ctx, id)
	return order, err
}

func (storage Storage) ListOrders(ctx context.Context) ([]models.Order, error) {
	rows, err := storage.Pool.Query(ctx, `
		SELECT id, status, total_kopecks, created_at
		FROM orders
		ORDER BY id DESC
		LIMIT 100
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []models.Order{}
	for rows.Next() {
		var order models.Order
		err = rows.Scan(&order.ID, &order.Status, &order.TotalKopecks, &order.CreatedAt)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for index := range orders {
		items, err := storage.GetOrderItems(ctx, orders[index].ID)
		if err != nil {
			return nil, err
		}
		orders[index].Items = items
	}
	return orders, nil
}

func (storage Storage) GetOrderItems(ctx context.Context, orderID int64) ([]models.OrderItem, error) {
	rows, err := storage.Pool.Query(ctx, `
		SELECT menu_item_id, name, price_kopecks, quantity
		FROM order_items
		WHERE order_id = $1
		ORDER BY menu_item_id
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.OrderItem
	for rows.Next() {
		var item models.OrderItem
		err = rows.Scan(&item.ItemID, &item.Name, &item.PriceKopecks, &item.Quantity)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
