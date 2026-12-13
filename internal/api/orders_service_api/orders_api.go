package orders_service_api

import (
	"coffee/internal/pb/orders_api"
	"coffee/internal/services/orderservice"
)

type OrdersServiceAPI struct {
	orders_api.UnimplementedOrdersServiceServer
	service *orderservice.Service
}

func NewOrdersServiceAPI(service *orderservice.Service) *OrdersServiceAPI {
	return &OrdersServiceAPI{service: service}
}
