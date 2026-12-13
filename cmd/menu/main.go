package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"coffee/config"
	"coffee/internal/bootstrap"
	"coffee/internal/consumer/order_consumer"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	cfg, err := config.Load("menu")
	if err != nil {
		log.Fatal(err)
	}

	storage := bootstrap.InitMenuStorage(cfg)
	defer storage.Pool.Close()
	cache := bootstrap.InitRedisStorage(cfg)
	defer cache.Client.Close()
	service := bootstrap.InitMenuService(storage, cache)
	server, gateway := bootstrap.InitMenuAPI(ctx, service)

	reader := bootstrap.InitConsumer(cfg)
	defer reader.Close()
	go order_consumer.Consume(ctx, reader, service)

	bootstrap.AppRun(ctx, cfg, server, gateway, "menu")
}
