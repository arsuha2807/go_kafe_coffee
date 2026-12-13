package orders_service_api

import (
	"context"

	"coffee/internal/api"
	"coffee/internal/pb/orders_api"
)

func (handler *OrdersServiceAPI) GetOrder(ctx context.Context, request *orders_api.GetOrderRequest) (*orders_api.Order, error) {
	order, err := handler.service.Get(ctx, request.GetId())
	if err != nil {
		return nil, api.Error(err)
	}
	return orderResponse(order), nil
}
