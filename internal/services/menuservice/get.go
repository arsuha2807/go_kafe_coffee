package menuservice

import (
	"context"
	"log"

	"coffee/internal/models"
)

func (service *Service) List(ctx context.Context) ([]models.MenuItem, error) {
	items, err := service.cache.Get(ctx)
	if err == nil {
		return items, nil
	}
	items, err = service.storage.ListMenu(ctx)
	if err != nil {
		return nil, err
	}
	err = service.cache.Set(ctx, items)
	if err != nil {
		log.Printf("cache menu: %v", err)
	}
	return items, nil
}

func (service *Service) GetItems(ctx context.Context, ids []int64) ([]models.MenuItem, error) {
	if err := validateIDs(ids); err != nil {
		return nil, err
	}
	return service.storage.GetMenuItems(ctx, ids)
}
