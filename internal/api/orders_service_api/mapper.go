package orders_service_api

import (
	"coffee/internal/models"
	"coffee/internal/pb/orders_api"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func orderResponse(order models.Order) *orders_api.Order {
	response := &orders_api.Order{
		Id:           order.ID,
		Status:       order.Status,
		TotalKopecks: order.TotalKopecks,
		CreatedAt:    timestamppb.New(order.CreatedAt),
	}
	for index := range order.Items {
		item := order.Items[index]
		response.Items = append(response.Items, &orders_api.OrderItem{
			ItemId:       item.ItemID,
			Name:         item.Name,
			PriceKopecks: item.PriceKopecks,
			Quantity:     item.Quantity,
		})
	}
	return response
}
