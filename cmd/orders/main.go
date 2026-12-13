package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"coffee/config"
	"coffee/internal/bootstrap"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	cfg, err := config.Load("orders")
	if err != nil {
		log.Fatal(err)
	}

	storage := bootstrap.InitOrderStorage(cfg)
	defer storage.Pool.Close()
	conn := bootstrap.InitMenuConnection(cfg)
	defer conn.Close()
	writer := bootstrap.InitProducer(cfg)
	defer writer.Close()

	service := bootstrap.InitOrdersService(storage, conn, writer)
	server, gateway := bootstrap.InitOrdersAPI(ctx, service)

	bootstrap.AppRun(ctx, cfg, server, gateway, "orders")
}
