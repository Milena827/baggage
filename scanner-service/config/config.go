package config

import (
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Kafka                  KafkaConfig            `yaml:"kafka"`
	ScannerServiceSettings ScannerServiceSettings `yaml:"scannerServiceSettings"`
}

type KafkaConfig struct {
	Host                 string `yaml:"host"`
	Port                 int    `yaml:"port"`
	BaggageScanTopicName string `yaml:"baggageScanTopicName"`
}

type ScannerServiceSettings struct {
	HTTPAddr string `yaml:"httpAddr"`
	GRPCAddr string `yaml:"grpcAddr"`
}

func LoadConfig(filename string) (*Config, error) {
	if strings.TrimSpace(filename) == "" {
		return nil, fmt.Errorf("не указан путь к файлу конфигурации")
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения файла конфига: %w", err)
	}

	var cfg Config

	decoder := yaml.NewDecoder(strings.NewReader(string(data)))
	decoder.KnownFields(true)

	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("ошибка парсинга YAML: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (cfg *Config) Validate() error {
	if cfg == nil {
		return fmt.Errorf("конфигурация не инициализирована")
	}

	if strings.TrimSpace(cfg.Kafka.Host) == "" {
		return fmt.Errorf("не указан адрес Kafka")
	}

	if cfg.Kafka.Port < 1 || cfg.Kafka.Port > 65535 {
		return fmt.Errorf("некорректный порт Kafka: %d", cfg.Kafka.Port)
	}

	if strings.TrimSpace(cfg.Kafka.BaggageScanTopicName) == "" {
		return fmt.Errorf("не указано имя Kafka topic")
	}

	if strings.TrimSpace(cfg.ScannerServiceSettings.HTTPAddr) == "" {
		return fmt.Errorf("не указан HTTP-адрес Scanner Service")
	}

	if strings.TrimSpace(cfg.ScannerServiceSettings.GRPCAddr) == "" {
		return fmt.Errorf("не указан gRPC-адрес Scanner Service")
	}

	return nil
}
