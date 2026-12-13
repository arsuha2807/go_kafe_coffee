package redisstorage

import (
	"coffee/internal/models"
	"context"
	"encoding/json"
)

func (cache Redis) Get(ctx context.Context) ([]models.MenuItem, error) {
	data, err := cache.Client.Get(ctx, MenuKey).Bytes()
	if err != nil {
		return nil, err
	}
	var items []models.MenuItem
	err = json.Unmarshal(data, &items)
	return items, err
}
