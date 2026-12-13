package orders_service_api

import (
	"context"

	"coffee/internal/api"
	"coffee/internal/pb/orders_api"

	"google.golang.org/protobuf/types/known/emptypb"
)

func (handler *OrdersServiceAPI) ListOrders(ctx context.Context, request *emptypb.Empty) (*orders_api.ListOrdersResponse, error) {
	orders, err := handler.service.List(ctx)
	if err != nil {
		return nil, api.Error(err)
	}
	response := &orders_api.ListOrdersResponse{}
	for index := range orders {
		order := orders[index]
		response.Orders = append(response.Orders, orderResponse(order))
	}
	return response, nil
}
