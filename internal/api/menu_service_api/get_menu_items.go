package menu_service_api

import (
	"context"

	"coffee/internal/api"
	"coffee/internal/pb/menu_api"
)

func (handler *MenuServiceAPI) GetMenuItems(ctx context.Context, request *menu_api.GetMenuItemsRequest) (*menu_api.GetMenuItemsResponse, error) {
	items, err := handler.service.GetItems(ctx, request.GetItemIds())
	if err != nil {
		return nil, api.Error(err)
	}
	return menuResponse(items), nil
}
