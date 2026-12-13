package order_consumer

import (
	"context"
	"encoding/json"
	"log"

	"coffee/internal/models"
	"coffee/internal/services/menuservice"

	"github.com/segmentio/kafka-go"
)

func Consume(ctx context.Context, reader *kafka.Reader, service *menuservice.Service) {
	for {
		message, err := reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Print(err)
			continue
		}

		var event models.OrderCreated
		err = json.Unmarshal(message.Value, &event)
		if err != nil {
			log.Printf("orders.created: %v", err)
			continue
		}
		err = service.HandleEvent(ctx, event)
		if err != nil {
			log.Printf("order %d: %v", event.OrderID, err)
		}
	}
}
