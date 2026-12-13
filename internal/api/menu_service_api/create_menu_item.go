package menu_service_api

import (
	"context"

	"coffee/internal/api"
	"coffee/internal/pb/menu_api"
)

func (handler *MenuServiceAPI) CreateMenuItem(ctx context.Context, request *menu_api.MenuInput) (*menu_api.MenuItem, error) {
	item, err := handler.service.Create(ctx, menuInput(request))
	if err != nil {
		return nil, api.Error(err)
	}
	return menuItem(item), nil
}
