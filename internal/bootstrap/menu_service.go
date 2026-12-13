package bootstrap

import (
	"coffee/internal/services/menuservice"
	"coffee/internal/storage/menustorage"
	"coffee/internal/storage/redisstorage"
)

func InitMenuService(storage *menustorage.Storage, cache redisstorage.Redis) *menuservice.Service {
	return menuservice.New(storage, cache)
}
