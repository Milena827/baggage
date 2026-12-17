package bootstrap

import (
	"fmt"

	"scanner-service/config"
	"scanner-service/internal/producer"
)

func InitProducer(cfg *config.Config) *producer.Producer {
	brokers := []string{fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)}
	return producer.NewProducer(brokers, cfg.Kafka.BaggageScanTopicName)
}
