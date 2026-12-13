package bootstrap

import (
	"coffee/internal/clients/menuclient"
	"coffee/internal/pb/menu_api"
	"coffee/internal/producer/order_producer"
	"coffee/internal/services/orderservice"
	"coffee/internal/storage/orderstorage"

	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
)

func InitOrdersService(storage *orderstorage.Storage, conn *grpc.ClientConn, writer *kafka.Writer) *orderservice.Service {
	menu := menuclient.Client{RPC: menu_api.NewMenuServiceClient(conn)}
	events := order_producer.Producer{Writer: writer}
	return orderservice.New(storage, menu, events)
}
