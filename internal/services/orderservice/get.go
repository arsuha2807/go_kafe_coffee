package orderservice

import (
	"context"

	"coffee/internal/models"
)

func (service *Service) Get(ctx context.Context, id int64) (models.Order, error) {
	if id <= 0 {
		return models.Order{}, models.ErrInvalid
	}
	return service.storage.GetOrder(ctx, id)
}

func (service *Service) List(ctx context.Context) ([]models.Order, error) {
	return service.storage.ListOrders(ctx)
}
