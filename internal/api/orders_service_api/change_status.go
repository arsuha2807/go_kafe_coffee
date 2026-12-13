package orders_service_api

import (
	"context"

	"coffee/internal/api"
	"coffee/internal/pb/orders_api"
)

func (handler *OrdersServiceAPI) ChangeStatus(ctx context.Context, request *orders_api.ChangeStatusRequest) (*orders_api.Order, error) {
	order, err := handler.service.ChangeStatus(ctx, request.GetId(), request.GetStatus())
	if err != nil {
		return nil, api.Error(err)
	}
	return orderResponse(order), nil
}
