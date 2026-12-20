package bootstrap

import (
	"fmt"

	"baggage-service/config"
	baggageconsumer "baggage-service/internal/consumer/baggage_consumer"
	baggageprocessor "baggage-service/internal/services/processors/baggage_processor"
)

func InitBaggageConsumer(
	cfg *config.Config,
	processor *baggageprocessor.BaggageProcessor,
) *baggageconsumer.Consumer {
	kafkaBrokers := []string{
		fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port),
	}

	return baggageconsumer.NewConsumer(
		processor,
		kafkaBrokers,
		cfg.Kafka.BaggageScanTopicName,
	)
}
