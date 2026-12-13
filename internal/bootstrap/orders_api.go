package bootstrap

import (
	"context"
	"log"

	"coffee/internal/api/orders_service_api"
	"coffee/internal/pb/orders_api"
	"coffee/internal/services/orderservice"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
)

func InitOrdersAPI(ctx context.Context, service *orderservice.Service) (*grpc.Server, *runtime.ServeMux) {
	api := orders_service_api.NewOrdersServiceAPI(service)
	server := grpc.NewServer()
	orders_api.RegisterOrdersServiceServer(server, api)

	gateway := runtime.NewServeMux(GatewayJSON)
	if err := orders_api.RegisterOrdersServiceHandlerServer(ctx, gateway, api); err != nil {
		log.Fatal(err)
	}
	return server, gateway
}
