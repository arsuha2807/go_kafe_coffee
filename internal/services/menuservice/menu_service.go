package menuservice

import (
	"context"
	"log"

	"coffee/internal/models"
)

type Storage interface {
	ListMenu(context.Context) ([]models.MenuItem, error)
	GetMenuItems(context.Context, []int64) ([]models.MenuItem, error)
	CreateMenuItem(context.Context, models.MenuInput) (models.MenuItem, error)
	UpdateMenuItem(context.Context, int64, models.MenuInput) (models.MenuItem, error)
	Stats(context.Context) ([]models.Stat, error)
	ApplyEvent(context.Context, models.OrderCreated) error
}

type Cache interface {
	Get(context.Context) ([]models.MenuItem, error)
	Set(context.Context, []models.MenuItem) error
	Delete(context.Context) error
}

type Service struct {
	storage Storage
	cache   Cache
}

func New(storage Storage, cache Cache) *Service {
	return &Service{
		storage: storage,
		cache:   cache,
	}
}

func (service *Service) clearCache(ctx context.Context) {
	if err := service.cache.Delete(ctx); err != nil {
		log.Printf("delete menu cache: %v", err)
	}
}
