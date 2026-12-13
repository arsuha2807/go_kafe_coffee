package bootstrap

import (
	"coffee/config"

	"github.com/segmentio/kafka-go"
)

func InitProducer(cfg config.Config) *kafka.Writer {
	return &kafka.Writer{
		Addr:         kafka.TCP(cfg.KafkaAddr),
		Topic:        cfg.KafkaTopic,
		BatchSize:    1,
		MaxAttempts:  1,
		RequiredAcks: kafka.RequireAll,
	}
}
