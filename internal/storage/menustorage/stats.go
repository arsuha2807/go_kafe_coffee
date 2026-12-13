package menustorage

import (
	"context"

	"coffee/internal/models"
)

func (storage Storage) Stats(ctx context.Context) ([]models.Stat, error) {
	rows, err := storage.Pool.Query(ctx, `
		SELECT id, name, ordered_quantity
		FROM menu_items
		ORDER BY ordered_quantity DESC, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var stats []models.Stat
	for rows.Next() {
		var stat models.Stat
		if err := rows.Scan(&stat.ItemID, &stat.Name, &stat.OrderedQuantity); err != nil {
			return nil, err
		}
		stats = append(stats, stat)
	}
	return stats, rows.Err()
}

func (storage Storage) ApplyEvent(ctx context.Context, event models.OrderCreated) error {
	tx, err := storage.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())

	const saveEvent = `INSERT INTO processed_events (event_id) VALUES ($1)
		ON CONFLICT DO NOTHING`
	result, err := tx.Exec(ctx, saveEvent, event.EventID)
	if err != nil || result.RowsAffected() == 0 {
		return err
	}

	const update = `UPDATE menu_items SET ordered_quantity = ordered_quantity + $2 WHERE id = $1`
	for index := range event.Items {
		item := event.Items[index]
		result, err = tx.Exec(ctx, update, item.ItemID, item.Quantity)
		if err != nil {
			return err
		}
		if result.RowsAffected() == 0 {
			return models.ErrNotFound
		}
	}
	return tx.Commit(ctx)
}
