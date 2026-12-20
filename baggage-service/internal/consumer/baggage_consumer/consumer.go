package baggageconsumer

import (
	"context"

	"baggage-service/internal/models"
)

type baggageProcessor interface {
	Handle(ctx context.Context, event *models.ScanEvent) error
}

type Consumer struct {
	baggageProcessor baggageProcessor
	kafkaBroker      []string
	topicName        string
}

func NewConsumer(
	baggageProcessor baggageProcessor,
	kafkaBroker []string,
	topicName string,
) *Consumer {
	return &Consumer{
		baggageProcessor: baggageProcessor,
		kafkaBroker:      kafkaBroker,
		topicName:        topicName,
	}
}
