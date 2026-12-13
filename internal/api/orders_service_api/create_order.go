package orders_service_api

import (
	"context"

	"coffee/internal/api"
	"coffee/internal/models"
	"coffee/internal/pb/orders_api"
)

func (handler *OrdersServiceAPI) CreateOrder(ctx context.Context, request *orders_api.CreateOrderRequest) (*orders_api.Order, error) {
	input := models.OrderInput{}
	for index := range request.Items {
		item := request.Items[index]
		input.Items = append(input.Items, models.Quantity{
			ItemID:   item.GetItemId(),
			Quantity: item.GetQuantity(),
		})
	}
	order, err := handler.service.Create(ctx, input)
	if err != nil {
		return nil, api.Error(err)
	}
	return orderResponse(order), nil
}
