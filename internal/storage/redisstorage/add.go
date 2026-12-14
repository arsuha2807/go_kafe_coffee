package redisstorage

import (
	"coffee/internal/models"
	"context"
	"encoding/json"
)

func (cache Redis) Set(ctx context.Context, items []models.MenuItem) error {
	data, err := json.Marshal(items)
	if err != nil {
		return err
	}
	return cache.Client.Set(ctx, MenuKey, data, 0).Err()
}
