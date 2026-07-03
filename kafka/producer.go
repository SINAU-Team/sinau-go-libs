package kafka

import (
	"context"
	"log"

	"github.com/SINAU-Team/sinau/libs/config"
	"github.com/confluentinc/confluent-kafka-go/kafka"
	"go.uber.org/fx"
)

// NewKafkaProducer creates a new KafkaProducer instance.
func NewKafkaProducer(cfg *config.Config, lc fx.Lifecycle) (*kafka.Producer, error) {
	kafkaConfig := cfg.Kafka
	var boostrapServers string
	for _, s := range kafkaConfig.BrokerURLs {
		boostrapServers += s + ","
	}
	boostrapServers = boostrapServers[:len(boostrapServers)-1]

	p, err := kafka.NewProducer(&kafka.ConfigMap{
		"bootstrap.servers": boostrapServers,
		"client.id":         kafkaConfig.ClientID,

		// reliability
		"acks":               "all",
		"enable.idempotence": true,
		"retries":            10,
		"retry.backoff.ms":   1000,

		// batching
		"linger.ms":          5,
		"batch.num.messages": 10000,

		// compression
		"compression.type": "snappy",

		// delivery timeout
		"message.timeout.ms": 30000,

		// performance
		"go.delivery.reports": true,
	})

	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			log.Println("[KAFKA_PRODUCER] on stop producer")
			p.Flush(5000)
			p.Close()
			return nil
		},
	})

	return p, nil
}
