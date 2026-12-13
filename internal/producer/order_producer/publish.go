package order_producer

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"strconv"

	"coffee/internal/models"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	Writer *kafka.Writer
}

func (producer Producer) SendOrderCreated(ctx context.Context, orderID int64, items []models.Quantity) error {
	event := models.OrderCreated{
		EventID: rand.Text(),
		OrderID: orderID,
		Items:   items,
	}
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return producer.Writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(strconv.FormatInt(orderID, 10)),
		Value: data,
	})
}
