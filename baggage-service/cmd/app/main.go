package main

import (
	"fmt"
	"log"
	"os"

	"baggage-service/config"
	"baggage-service/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	baggageStorage := bootstrap.InitPGStorage(cfg)
	defer baggageStorage.Close()

	baggageCache := bootstrap.InitRedisCache(cfg)
	defer func() {
		if err := baggageCache.Close(); err != nil {
			log.Printf("ошибка закрытия Redis: %v", err)
		}
	}()

	baggageService := bootstrap.InitBaggageService(baggageStorage, baggageCache, cfg)
	baggageProcessor := bootstrap.InitBaggageProcessor(baggageService)
	baggageConsumer := bootstrap.InitBaggageConsumer(cfg, baggageProcessor)
	baggageApi := bootstrap.InitBaggageAPI(baggageService)

	bootstrap.AppRun(baggageApi, baggageConsumer)
}
