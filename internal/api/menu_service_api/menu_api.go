package menu_service_api

import (
	"coffee/internal/pb/menu_api"
	"coffee/internal/services/menuservice"
)

type MenuServiceAPI struct {
	menu_api.UnimplementedMenuServiceServer
	service *menuservice.Service
}

func NewMenuServiceAPI(service *menuservice.Service) *MenuServiceAPI {
	return &MenuServiceAPI{service: service}
}
