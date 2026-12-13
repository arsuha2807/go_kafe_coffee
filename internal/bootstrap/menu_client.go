package bootstrap

import (
	"coffee/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
)

func InitMenuConnection(cfg config.Config) *grpc.ClientConn {
	conn, err := grpc.NewClient(cfg.MenuGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	return conn
}
