package menu_service_api

import (
	"context"

	"coffee/internal/api"
	"coffee/internal/pb/menu_api"

	"google.golang.org/protobuf/types/known/emptypb"
)

func (handler *MenuServiceAPI) ListMenu(ctx context.Context, request *emptypb.Empty) (*menu_api.GetMenuItemsResponse, error) {
	items, err := handler.service.List(ctx)
	if err != nil {
		return nil, api.Error(err)
	}
	return menuResponse(items), nil
}
