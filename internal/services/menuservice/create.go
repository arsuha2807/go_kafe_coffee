package menuservice

import (
	"context"
	"strings"

	"coffee/internal/models"
)

func (service *Service) Create(ctx context.Context, input models.MenuInput) (models.MenuItem, error) {
	input.Name = strings.TrimSpace(input.Name)
	if err := validateItem(input); err != nil {
		return models.MenuItem{}, err
	}
	item, err := service.storage.CreateMenuItem(ctx, input)
	if err != nil {
		return models.MenuItem{}, err
	}
	service.clearCache(ctx)
	return item, nil
}
