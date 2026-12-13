package orderservice

import (
	"context"

	"coffee/internal/models"
)

type Storage interface {
	SaveOrder(context.Context, models.Order) (models.Order, error)
	GetOrder(context.Context, int64) (models.Order, error)
	ListOrders(context.Context) ([]models.Order, error)
	SetStatus(context.Context, int64, string, string) (models.Order, error)
}

type Menu interface {
	GetItems(context.Context, []int64) ([]models.MenuItem, error)
}

type Producer interface {
	SendOrderCreated(context.Context, int64, []models.Quantity) error
}

type Service struct {
	storage  Storage
	menu     Menu
	producer Producer
}

func New(storage Storage, menu Menu, producer Producer) *Service {
	return &Service{
		storage:  storage,
		menu:     menu,
		producer: producer,
	}
}
