package bootstrap

import (
	"log"

	"coffee/config"
	"coffee/internal/storage/menustorage"
)

func InitMenuStorage(cfg config.Config) *menustorage.Storage {
	storage, err := menustorage.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	return storage
}
