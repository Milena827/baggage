package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"scanner-service/config"
	"scanner-service/internal/bootstrap"
)

func main() {
	configPath := os.Getenv("configPath")
	if configPath == "" {
		configPath = "config.yaml"
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		panic(fmt.Sprintf("ошибка загрузки конфига: %v", err))
	}

	scannerProducer := bootstrap.InitProducer(cfg)
	defer scannerProducer.Close()

	scannerAPI := bootstrap.InitScannerAPI(scannerProducer)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	if err := bootstrap.AppRun(ctx, scannerAPI, cfg); err != nil {
		panic(fmt.Sprintf("ошибка запуска Scanner Service: %v", err))
	}
}
