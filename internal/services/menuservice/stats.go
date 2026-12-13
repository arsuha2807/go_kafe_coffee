package menuservice

import (
	"context"

	"coffee/internal/models"
)

func (service *Service) Stats(ctx context.Context) ([]models.Stat, error) {
	return service.storage.Stats(ctx)
}

func (service *Service) HandleEvent(ctx context.Context, event models.OrderCreated) error {
	if err := validateEvent(event); err != nil {
		return err
	}
	return service.storage.ApplyEvent(ctx, event)
}
