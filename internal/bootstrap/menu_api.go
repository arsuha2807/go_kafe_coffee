package bootstrap

import (
	"context"
	"log"

	"coffee/internal/api/menu_service_api"
	"coffee/internal/pb/menu_api"
	"coffee/internal/services/menuservice"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
)

func InitMenuAPI(ctx context.Context, service *menuservice.Service) (*grpc.Server, *runtime.ServeMux) {
	api := menu_service_api.NewMenuServiceAPI(service)
	server := grpc.NewServer()
	menu_api.RegisterMenuServiceServer(server, api)

	gateway := runtime.NewServeMux(GatewayJSON)
	if err := menu_api.RegisterMenuServiceHandlerServer(ctx, gateway, api); err != nil {
		log.Fatal(err)
	}
	return server, gateway
}
