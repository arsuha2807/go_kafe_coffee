package redisstorage

import (
	"coffee/internal/models"
	"context"
	"encoding/json"
	"time"
)

func (cache Redis) Set(ctx context.Context, items []models.MenuItem) error {
	data, err := json.Marshal(items)
	if err != nil {
		return err
	}
	return cache.Client.Set(ctx, MenuKey, data, 30*time.Second).Err()
}
