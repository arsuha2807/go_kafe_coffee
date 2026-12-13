package bootstrap

import (
	"log"

	"coffee/config"
	"coffee/internal/storage/orderstorage"
)

func InitOrderStorage(cfg config.Config) *orderstorage.Storage {
	storage, err := orderstorage.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	return storage
}
