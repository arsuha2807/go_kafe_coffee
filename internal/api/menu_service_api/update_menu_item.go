package menu_service_api

import (
	"context"

	"coffee/internal/api"
	"coffee/internal/pb/menu_api"
)

func (handler *MenuServiceAPI) UpdateMenuItem(ctx context.Context, request *menu_api.UpdateMenuItemRequest) (*menu_api.MenuItem, error) {
	item, err := handler.service.Update(ctx, request.GetId(), menuInput(request.GetItem()))
	if err != nil {
		return nil, api.Error(err)
	}
	return menuItem(item), nil
}
