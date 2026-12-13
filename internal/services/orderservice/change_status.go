package orderservice

import (
	"context"

	"coffee/internal/models"
)

func (service *Service) ChangeStatus(ctx context.Context, id int64, next string) (models.Order, error) {
	if id <= 0 || (next != "preparing" && next != "ready") {
		return models.Order{}, models.ErrInvalid
	}
	order, err := service.storage.GetOrder(ctx, id)
	if err != nil {
		return models.Order{}, err
	}
	requiredStatus := "created"
	if next == "ready" {
		requiredStatus = "preparing"
	}
	if order.Status != requiredStatus {
		return models.Order{}, models.ErrConflict
	}
	return service.storage.SetStatus(ctx, id, order.Status, next)
}
