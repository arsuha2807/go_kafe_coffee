package menuservice

import (
	"context"
	"strings"

	"coffee/internal/models"
)

func (service *Service) Update(ctx context.Context, id int64, input models.MenuInput) (models.MenuItem, error) {
	if id <= 0 {
		return models.MenuItem{}, models.ErrInvalid
	}
	input.Name = strings.TrimSpace(input.Name)
	if err := validateItem(input); err != nil {
		return models.MenuItem{}, err
	}
	item, err := service.storage.UpdateMenuItem(ctx, id, input)
	if err != nil {
		return models.MenuItem{}, err
	}
	service.clearCache(ctx)
	return item, nil
}
