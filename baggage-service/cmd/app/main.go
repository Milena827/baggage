package main

import (
	"fmt"
	"os"

	"baggage-service/config"
	"baggage-service/internal/bootstrap"
	baggageconsumer "baggage-service/internal/consumer/baggage_consumer"
)

func main() {
	configPath := os.Getenv("configPath")
	if configPath == "" {
		configPath = "config.yaml"
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	storage := bootstrap.InitPGStorage(cfg)
	defer storage.Close()

	cache := bootstrap.InitRedisCache(cfg)
	service := bootstrap.InitBaggageService(storage, cache, cfg)

	brokers := []string{fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)}
	consumer := baggageconsumer.NewConsumer(brokers, cfg.Kafka.BaggageScanTopicName, service)
	defer consumer.Close()

	apiServer := bootstrap.InitBaggageAPI(service)

	bootstrap.AppRun(apiServer, consumer)
}
