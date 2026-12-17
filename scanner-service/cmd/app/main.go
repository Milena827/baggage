package main

import (
	"fmt"
	"os"

	"scanner-service/config"
	scannerapiserver "scanner-service/internal/api/scanner_api_server"
	"scanner-service/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		cfg, err = config.LoadConfig("config.yaml")
		if err != nil {
			panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
		}
	}

	kafkaProducer := bootstrap.InitProducer(cfg)
	defer kafkaProducer.Close()

	apiServer := scannerapiserver.NewServer(kafkaProducer)

	bootstrap.AppRun(apiServer, cfg)
}
